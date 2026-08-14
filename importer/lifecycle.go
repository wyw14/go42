package importer

import (
	"example.com/go42/catalog"
	"time"
)

func Expire(store *catalog.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
