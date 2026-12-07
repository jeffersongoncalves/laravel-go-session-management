// Package sessionmanagement manages the database session driver's sessions in Laravel for Go:
// list a user's active sessions (device, IP, last activity), revoke one, revoke all of a user's
// other sessions, and prune expired ones (session:prune, scheduled daily).
package sessionmanagement

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/schedule"
)

// Session is a stored session, without its payload.
type Session struct {
	ID           string
	UserID       *int64
	IPAddress    *string
	UserAgent    *string
	LastActivity time.Time
}

// IsExpired reports whether the session idled out (SESSION_LIFETIME).
func (s Session) IsExpired(ctx context.Context) bool {
	return s.LastActivity.Before(ExpiresBefore(ctx))
}

// IsCurrent reports whether this is the session of the request being handled (pass
// r.Session().ID()).
func (s Session) IsCurrent(currentID string) bool { return s.ID == currentID }

// ExpiresBefore is the instant before which idle sessions have expired.
func ExpiresBefore(ctx context.Context) time.Time {
	return time.Now().Add(-config.From(ctx).Session.Lifetime)
}

func sessions(ctx context.Context) *db.Query {
	cfg := config.From(ctx).Session
	q := db.Table(cfg.Table)
	if cfg.Connection != "" {
		q = q.On(db.From(db.Connection(ctx, cfg.Connection)))
	}
	return q
}

var columns = []string{"id", "user_id", "ip_address", "user_agent", "last_activity"}

// ForUser returns userID's active sessions, most recent first.
func ForUser(ctx context.Context, userID int64) ([]Session, error) {
	return sessions(ctx).Select(columns...).Where("user_id", "=", userID).
		Where("last_activity", ">=", ExpiresBefore(ctx)).OrderByDesc("last_activity").Get[Session](ctx)
}

// Active returns the active sessions of every user (and guests when includeGuests), most
// recent first.
func Active(ctx context.Context, includeGuests bool) ([]Session, error) {
	q := sessions(ctx).Select(columns...).Where("last_activity", ">=", ExpiresBefore(ctx))
	if !includeGuests {
		q = q.WhereNotNull("user_id")
	}
	return q.OrderByDesc("last_activity").Get[Session](ctx)
}

// Revoke deletes the given sessions and returns how many were deleted.
func Revoke(ctx context.Context, ids ...string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return sessions(ctx).WhereIn("id", ids).Delete(ctx)
}

// RevokeUser deletes every session of userID except except (usually the current one; "" keeps
// none).
func RevokeUser(ctx context.Context, userID int64, except string) (int64, error) {
	q := sessions(ctx).Where("user_id", "=", userID)
	if except != "" {
		q = q.Where("id", "<>", except)
	}
	return q.Delete(ctx)
}

// Prune deletes expired sessions and returns how many were deleted.
func Prune(ctx context.Context) (int64, error) {
	return sessions(ctx).Where("last_activity", "<", ExpiresBefore(ctx)).Delete(ctx)
}

// PruneCommand is session:prune.
type PruneCommand struct{}

func (PruneCommand) Name() string        { return "session:prune" }
func (PruneCommand) Description() string { return "Delete expired database sessions" }
func (PruneCommand) Run(ctx context.Context, out *console.Console) error {
	n, err := Prune(ctx)
	if err != nil {
		return err
	}
	out.Infof("%d expired session(s) pruned.", n)
	return nil
}

// Package registers session:prune and schedules it daily.
type Package struct{}

// New returns the package.
func New() *Package { return &Package{} }

// Register adds the command and the daily prune.
func (*Package) Register(app *laravel.Registrar) error {
	app.Commands(PruneCommand{})
	app.Schedule(func(_ context.Context, s *schedule.Schedule) {
		s.Call("session:prune", func(ctx context.Context) error {
			_, err := Prune(ctx)
			return err
		}).Daily()
	})
	return nil
}
