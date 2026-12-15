package sessiongormstore

import (
	"cmp"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gorilla/securecookie"
	gsessions "github.com/gorilla/sessions"
	"github.com/wader/gormstore/v2"
	"gorm.io/gorm"
)

// defaultTableName is the table gormstore uses when none is configured
const defaultTableName = "sessions"

type GormStore interface {
	sessions.Store
}

type gormStore struct {
	*gormstore.Store
	db    *gorm.DB
	table string
}

// Get goes through this store, so the registry calls New below rather than the library's
func (s *gormStore) Get(r *http.Request, name string) (*gsessions.Session, error) {
	return gsessions.GetRegistry(r).Get(s, name)
}

// New is the library's New without its write of MaxAge to the store and its codecs on every call, which races with
// concurrent requests reading them: https://github.com/wader/gormstore/issues/66
func (s *gormStore) New(r *http.Request, name string) (*gsessions.Session, error) {
	session := gsessions.NewSession(s, name)
	opts := *s.SessionOpts
	session.Options = &opts
	session.IsNew = true

	if stored := s.stored(r, name); stored != nil &&
		securecookie.DecodeMulti(name, stored.Data, &session.Values, s.Codecs...) == nil {
		session.ID = stored.ID
		session.IsNew = false
	}
	return session, nil
}

type storedSession struct {
	ID   string
	Data string
}

// stored is the unexpired session the cookie of the request names, if any
func (s *gormStore) stored(r *http.Request, name string) *storedSession {
	cookie, err := r.Cookie(name)
	if err != nil {
		return nil
	}
	var id string
	if securecookie.DecodeMulti(name, cookie.Value, &id, s.Codecs...) != nil {
		return nil
	}
	stored := &storedSession{}
	result := s.db.Table(s.table).Where("id = ? AND expires_at > ?", id, time.Now()).Limit(1).Find(stored)
	if result.Error != nil || result.RowsAffected == 0 {
		return nil
	}
	return stored
}

type GormCleanupFunc func(s *gormstore.Store)

type Options struct {
	gormStoreOptions gormstore.Options
	sessionOptions   sessions.Options
	KeyPairs         [][]byte
	cleanupEnabled   bool
	cleanupInterval  time.Duration
	cleanupFunc      *GormCleanupFunc
}

// New constructs a new store
func New(db *gorm.DB, options ...Option) GormStore {
	opts := &Options{gormStoreOptions: gormstore.Options{},
		KeyPairs:       make([][]byte, 0),
		cleanupEnabled: false,
	}

	for _, o := range options {
		o.Apply(opts)
	}

	store := gormstore.NewOptions(db, opts.gormStoreOptions, opts.KeyPairs...)

	if opts.cleanupEnabled && opts.cleanupFunc == nil {
		quit := make(chan struct{})
		go store.PeriodicCleanup(opts.cleanupInterval, quit)
	}

	if opts.cleanupEnabled && opts.cleanupFunc != nil {
		run := *opts.cleanupFunc
		run(store)
	}

	g := &gormStore{Store: store, db: db, table: cmp.Or(opts.gormStoreOptions.TableName, defaultTableName)}
	g.Options(opts.sessionOptions)
	return g
}

// Options also hands MaxAge to the codecs, which the library's New did on every call
func (s *gormStore) Options(options sessions.Options) {
	s.SessionOpts = options.ToGorillaOptions()
	s.MaxAge(s.SessionOpts.MaxAge)
}

type Option interface {
	Apply(o *Options)
}

type OptionFunc func(o *Options)

func (f OptionFunc) Apply(o *Options) {
	f(o)
}

// WithGormStoreOpts exposes option to configure underlying gormstore
func WithGormStoreOpts(options gormstore.Options) Option {
	return OptionFunc(func(o *Options) {
		o.gormStoreOptions = options
	})
}

// WithSessionOpts exposes option to configure Gorilla session options
func WithSessionOpts(options sessions.Options) Option {
	return OptionFunc(func(o *Options) {
		o.sessionOptions = options
	})
}

// WithKeyPairs exposes option to configure key pairs
func WithKeyPairs(keyPairs ...[]byte) Option {
	return OptionFunc(func(o *Options) {
		o.KeyPairs = keyPairs
	})
}

// WithCleanup exposes option to configure periodic session cleanup with a simple go routine
func WithCleanup(d time.Duration) Option {
	return OptionFunc(func(o *Options) {
		o.cleanupEnabled = true
		o.cleanupInterval = d
	})
}

// WithCleanupFunc exposes option to configure cleanup with a function allowing fine-granular control
func WithCleanupFunc(f GormCleanupFunc) Option {
	return OptionFunc(func(o *Options) {
		o.cleanupEnabled = true
		o.cleanupFunc = &f
	})
}
