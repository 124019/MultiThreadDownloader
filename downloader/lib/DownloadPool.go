package lib

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type Pool struct {
	// INIT
	cfg MultiTGetConfig

	// RUN
	queueCh      chan Task
	forceCloseCh chan struct{} // Recommend don't use it, it will shut down the pool immedietly
	closeCh      chan struct{}

	// Run CONFIG
	loadLocalTask bool

	// STATUS
	started *atomic.Bool
	closed  *atomic.Bool
	wg      *sync.WaitGroup
}

func NewPool(cfg MultiTGetConfig, toLoadLocalTask bool) (Pool, error) {
	// Provide the minimum assurance necessary to run but not just run it directly, use Run to run it.
	if err := cfg.checkConfig(); err != nil {
		return Pool{}, fmt.Errorf("Pool INIT ERROR(CONFIG ERROR): %v", err)
	}
	// Set the value of queue to 1000, it is enough for most cases
	return Pool{cfg: cfg, started: new(atomic.Bool), closed: new(atomic.Bool), closeCh: make(chan struct{}, cfg.MaxConcurrent), queueCh: make(chan Task, 1000), forceCloseCh: make(chan struct{}), wg: &sync.WaitGroup{}, loadLocalTask: toLoadLocalTask}, nil
}

func (p *Pool) Run() { // Block the main thread until the pool is completly started
	func() { // Load the tasks to the queue
		savedTasks, err := loadTask()
		if err != nil {
			log.Fatalf("Pool INIT ERROR(LOAD TASK ERROR): %v", err) // After add the frontend, it should be changed to return a error message to the frontend
		}
		for _, task := range savedTasks {
			p.queueCh <- task // Return tasks to the queue
		}
	}()
	
	goroutineReadyCh := make(chan struct{}) // While goroutine is ready, it will send a struct{} to this channel
	p.wg.Go(func() { // This goroutine is used to ensure all worker goroutines have been started
		closeWorkerCh := make(chan struct{}, p.cfg.MaxConcurrent)
		closeSygnalCh := make(chan struct{})
		for i := 0; i < p.cfg.MaxConcurrent; i++ { // Recieve task and work
			p.wg.Go(func() {
				goroutineReadyCh <- struct{}{}
			workerLoop:
				for {
					select {
					case <-p.closeCh: // Shut down part, if the pool should be closed, it (the loop) will finish the working task and close.
						closeWorkerCh <- struct{}{}
						break workerLoop
					default: // Because if both the closeCh and workCh is already can be selected, Golang will choose them randomly, so check the closeCh first.
						select {
						case task := <-p.queueCh: // The working part
							finish, err := MultiTGet(task, p.cfg)
							if finish != true || err != nil {
								fmt.Printf("Task failed:\n%v\n", err)
								// WORKING PART MAY BE SHOULD CHANGE A LITTLE BIT...
							}
						case <-p.closeCh: // Recheck closeCh to avoid can't close the loop if the chan is not in working status
							closeWorkerCh <- struct{}{}
							break workerLoop
						}
					}
				}
			})
		}

		func() { // To ensure all worker loops have been closed
			for i := 0; i < p.cfg.MaxConcurrent; i++ {
				<-closeWorkerCh
			}
			close(closeWorkerCh)
			closeSygnalCh <- struct{}{}
			close(closeSygnalCh)
			p.closed.Store(true)
		}()

		for { // Recycle the unfinished tasks
			<-closeSygnalCh
			var notFinishedTaskArray []Task
			for {
				notFinishedTask, open := <-p.queueCh
				if !open {
					break
				}
				notFinishedTaskArray = append(notFinishedTaskArray, notFinishedTask)
			}
			// Save the unfinished task to p.notFinishedTask, and then return
		}
	})

	func() { // Check if the pool is completly started, and block the thread until it is started
		for i := 0; i < p.cfg.MaxConcurrent; i++ {
			<-goroutineReadyCh
		}
		close(goroutineReadyCh)
		p.started.Store(true)
	}()
}

func (p *Pool) Submit(task Task) error { // Submit task to the pool queue, but not start directly
	p.queueCh <- task
	return nil // Can use this function to block the main thread
}

func (p *Pool) ForceClose() {
	 // Shouldn't use it, it isn't finished the developing yet.
	// Just Shut down the pool immedietly, not recommended to use it, it may cause some tasks not finished.
	// I don't know how to Shut it down immedietly, and it is not safe. If users want to do like that, they should use Task Manager to stop it.
}

func (p *Pool) Close(toSaveTask bool) (*chan Task, error) { // Close the pool gracefully, wait for all tasks in downloading or working to finish, and save the task didn't finished
	// If you needs to stop the app, you needs to use `saveTask(p.Close())` to save the unfinished tasks.
	// Need to be put at the end of the main function, and wait for all tasks to finish, then close the pool gracefully.
	for i := 0; i < p.cfg.MaxConcurrent; i++ { // To close all worker loops, then the worker loops will close the pool
		p.closeCh <- struct{}{}
	}
	p.wg.Wait()
	
	for {
		// Check if the pool is closed by check the pool `closed` status
		if p.closed.Load() {
			break
		}
		time.Sleep(time.Millisecond * 10)
	}

	if toSaveTask {
		if err := saveTask(p.queueCh); err != nil {
			return nil, fmt.Errorf("Pool CLOSE ERROR(SAVE TASK ERROR): %v", err)
		}
		return nil, nil
	}
	return &p.queueCh, nil
}

func saveTask(ufTaskCh chan Task) error {// Save the unfinished tasks
	taskPath := "./state/ufTasks.tmp"
	fmt.Println("Save unfinished tasks to " + taskPath)
	
	ufTasks := []Task{}
	for {
		ufTask, open := <-ufTaskCh
		if !open {
			break
		}
		ufTasks = append(ufTasks, ufTask)
	}

	data, err := json.MarshalIndent(ufTasks, "", "  ")
	if err != nil {
		return fmt.Errorf("save unfinished tasks failed: %v", err)
	}

	if err := os.WriteFile(taskPath, data, 0644); err != nil {
		return fmt.Errorf("save unfinished tasks failed: %v", err)
	}
	return nil
}

func loadTask() ([]Task, error) { // To load the unfinished tasks to an array
	taskPath := "./state/ufTasks.tmp"

	data, err := os.ReadFile(taskPath)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (oldPool *Pool) Restart(cfg MultiTGetConfig) error { // If you change the config, you should restart the pool to make it work with new config.
	newPool, err := NewPool(cfg, false)
	if err != nil {
		return fmt.Errorf("restart pool failed(can't create new pool): %v", err)
	}
	oldQueue, err := oldPool.Close(false)
	newPool.queueCh = *oldQueue
	newPool.Run()
	if err != nil {
		return fmt.Errorf("restart pool failed: %v", err)
	}
	*oldPool = newPool
	return nil
}

func (cfg MultiTGetConfig) checkConfig() error { // To avoid the config error, but only a minimal protection check.
	// I can't find anyway better than this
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
	return errors.Join(errs...)
}
