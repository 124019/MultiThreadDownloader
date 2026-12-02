package lib

import (
	"fmt"
	"sync"
)

type Pool struct {
	// INIT
    cfg MultiTGetConfig

	// RUN
	queue chan Task
	forceCloseCh chan struct{} // Recommend don't use it, it will shut down the pool immedietly
	workCh chan Task


	// STATUS
	started bool // Use Run to run, can't use NewPool directly
	closed bool
	wg *sync.WaitGroup
}

func NewPool(cfg MultiTGetConfig) (Pool, error) {
	// Provide the minimum assurance necessary to run but not just run it directly, use Run to run it.
	if errs := cfg.checkConfig(); errs != nil {
	    return Pool{}, fmt.Errorf("Pool INIT ERROR(CONFIG ERROR): %v", errs)
	}
	// Set the value of queue to 1000, it is enough for most cases
	return Pool{cfg: cfg, started: false, closed: false, queue: make(chan Task, 1000), forceCloseCh: make(chan struct{}), workCh: make(chan Task, cfg.MaxConcurrent)}, nil
}

func (p *Pool) Run() {
	// TODO: Load the pool and keep it running
}

func (p *Pool) Submit(task Task) {
	// TODO: Submit task to the pool queue, but not start directly
}

func (p *Pool) ForceClose() {
	// TODO: Just Shut down the pool immedietly, not recommended to use it, it may cause some tasks not finished.
}

func (p *Pool) Close() {
	// TODO: Close the pool gracefully, wait for all tasks in downloading or working to finish, and save the task didn't finished
}

func (oldPool *Pool) Restart(cfg MultiTGetConfig) error { // If you change the config or you think it is necessary to restart the pool, you should restart the pool to make it work with new config.
	newPool, err := NewPool(cfg)
	if err != nil {
		return fmt.Errorf("restart pool failed(cant create new pool): %v", err)
	}
	newPool.Run()
	oldPool.Close()
	*oldPool = newPool
	return nil
}

func (cfg MultiTGetConfig)checkConfig() []error {
	errs := []error{}
	if cfg.SingleChunkTimeout <= 0 {
		errs = append(errs, fmt.Errorf("single chunk timeout less than or equals to 0"))
	}
	if cfg.RetryTimeInterval <= 0 {
		errs = append(errs, fmt.Errorf("retry time interval less than or equals to 0"))
	}
	if cfg.MaxDownloadThread <= 0 {
		errs = append(errs, fmt.Errorf("max download thread less than or equals to 0"))
	}
	if cfg.MaxWritingThread <= 0 {
		errs = append(errs, fmt.Errorf("max writing thread less than or equals to 0"))
	}
	if cfg.MaxRetryTimes <= 0 {
		errs = append(errs, fmt.Errorf("max retry times less than or equals to 0"))
	}
	if cfg.MaxConcurrent <= 0 {
		errs = append(errs, fmt.Errorf("max concurrent less than or equals to 0"))
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}