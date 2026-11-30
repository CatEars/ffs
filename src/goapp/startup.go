package main

import (
	"catears/ffs/goapp/cache"
	"catears/ffs/goapp/config"
	appdisks "catears/ffs/goapp/disks"
	"catears/ffs/goapp/thumbnails"
	"catears/ffs/goapp/uploading"
	bookingstore "catears/ffs/lib/booking-store"
	"catears/ffs/lib/disks"
	"catears/ffs/lib/ffslog"
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func resolveCacheFolder() (string, error) {
	cacheRoot := config.Config.CacheRoot()
	if cacheRoot != "" {
		return cacheRoot, nil
	}

	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "ffs-cachedir-") {
			return path.Join(os.TempDir(), entry.Name()), nil
		}
	}

	return os.MkdirTemp("", "ffs-cachedir-*")
}

var thumbnailWaitDuration time.Duration = time.Second * 5

func runSlowIndependentWorkerThreads(ctx context.Context, wg *sync.WaitGroup) {
	var targetThumbnailThreads int32 = 3
	var currentThreads = atomic.Int32{}
	var quitChan chan int = make(chan int, targetThumbnailThreads)
	var workerThread = func() {
		currentThreads.Add(1)
		thumbnails.SlowThumbnailWorkerThread(ctx)
		currentThreads.Add(-1)
		quitChan <- 1
	}
	for {
		currThreadsSnapshot := currentThreads.Load()
		for currThreadsSnapshot < targetThumbnailThreads {
			wg.Go(workerThread)
			currThreadsSnapshot += 1
		}
		select {
		case <-ctx.Done():
			return
		case <-quitChan:
			continue
		case <-time.After(time.Minute * 5):
			continue
		}
	}
}

func runFastIndependentWorkerThreads(ctx context.Context, wg *sync.WaitGroup) {
	var targetThumbnailThreads int32 = 9
	var currentThreads = atomic.Int32{}
	var quitChan chan int = make(chan int, targetThumbnailThreads)
	var workerThread = func() {
		currentThreads.Add(1)
		thumbnails.FastThumbnailWorkerThread(ctx)
		currentThreads.Add(-1)
		quitChan <- 1
	}
	for {
		currThreadsSnapshot := currentThreads.Load()
		for currThreadsSnapshot < targetThumbnailThreads {
			wg.Go(workerThread)
			currThreadsSnapshot += 1
		}
		select {
		case <-ctx.Done():
			return
		case <-quitChan:
			continue
		case <-time.After(time.Minute * 5):
			continue
		}
	}
}

func runPromotionIndependentWorkerThreads(ctx context.Context, wg *sync.WaitGroup) {
	var targetThumbnailThreads int32 = 2
	var currentThreads = atomic.Int32{}
	var quitChan chan int = make(chan int, targetThumbnailThreads)
	var workerThread = func() {
		currentThreads.Add(1)
		thumbnails.PromotionThumbnailWorkerThread(ctx)
		currentThreads.Add(-1)
		quitChan <- 1
	}
	for {
		currThreadsSnapshot := currentThreads.Load()
		for currThreadsSnapshot < targetThumbnailThreads {
			wg.Go(workerThread)
			currThreadsSnapshot += 1
		}
		select {
		case <-ctx.Done():
			return
		case <-quitChan:
			continue
		case <-time.After(time.Minute * 5):
			continue
		}
	}
}

func InfinitelyRunThumbnailBackgroundProcess(ctx context.Context) {
	ffslog.Print("Starting thumbnail generator")
	slowWg := sync.WaitGroup{}
	fastWg := sync.WaitGroup{}
	promotionWg := sync.WaitGroup{}
	go runSlowIndependentWorkerThreads(ctx, &slowWg)
	go runFastIndependentWorkerThreads(ctx, &fastWg)
	go runPromotionIndependentWorkerThreads(ctx, &promotionWg)
	for {
		disks := appdisks.DiskStore.AllDisks()
		for _, disk := range disks {
			select {
			case <-ctx.Done():
				return
			default:
				thumbnails.RegisterNavigationEvent(disk, ".")
			}
		}

		select {
		case <-ctx.Done():
			slowWg.Wait()
			fastWg.Wait()
			promotionWg.Wait()
			return
		case <-time.After(time.Hour):
			continue
		}
	}
}

func InifintelyRunThumbnailCleanupProcess(ctx context.Context) {
	ffslog.Print("Starting stale thumbnail cleaner")
	for {
		select {
		case <-ctx.Done():
			return
		default:
			thumbnails.FindAndRemoveStaleThumbnails(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(thumbnailWaitDuration):
				continue
			}
		}
	}
}

func RunStartup(ctx context.Context) {
	d, _ := os.Getwd()
	ffslog.Printf("Starting ffs from %s", d)
	env := config.Config.Env()
	if env == "" {
		config.Config.SetConfig("FFS_ENV", "dev")
	}

	if config.Config.DevMode() {
		cwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		err = os.Chdir(filepath.Dir(cwd))
		if err != nil {
			panic(err)
		}
		config.Config.SetConfig("FFS_USERS_FILE", path.Join("data", "users-file.json"))

		thumbnailWaitDuration = time.Second * 45
	}

	storeRoot := config.Config.StoreRoot()
	if storeRoot == "" {
		config.Config.SetConfig("FFS_STORE_ROOT", d)
	}

	cacheDir := config.Config.CacheRoot()
	if cacheDir == "" {
		dir, err := resolveCacheFolder()
		if err != nil {
			panic(err)
		}
		config.Config.SetConfig("FFS_CACHE_ROOT", dir)
	}
	cache.InitializeCacheFolders()

	appdisks.InitializeDisks(disks.NewPhysicalDisk(config.Config.StoreRoot()))
	uploadDisk, err := cache.UploadFolder.Get()
	if err != nil {
		panic(err)
	}
	uploading.InitUploadStore(bookingstore.New(uploadDisk))

	go InfinitelyRunThumbnailBackgroundProcess(ctx)
	go InifintelyRunThumbnailCleanupProcess(ctx)
}
