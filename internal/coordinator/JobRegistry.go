package coordinator

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

type JobStatus string

const (
	PENDING       JobStatus = "PENDING"
	SCHEDULED     JobStatus = "SCHEDULED"
	RUNNING       JobStatus = "RUNNING"
	CHECKPOINTING JobStatus = "CHECKPOINTING"
	SUCCEEDED     JobStatus = "SUCCEEDED"
	FAILED        JobStatus = "FAILED"
	CANCELED      JobStatus = "CANCELED"
)

type JobInfo struct {
	JobId           string
	UserName        string
	Image           string
	Command         []string
	Cpu             int32
	Gpu             int32
	Ram             int32
	Status          JobStatus
	AssignedAgentId string
	Epoch           int64
	CreatedAt       time.Time
}

type JobRegistry struct {
	jobs map[string]JobInfo
	mu   sync.RWMutex
}

func NewJobRegistry() *JobRegistry {
	return &JobRegistry{
		jobs: make(map[string]JobInfo),
		mu:   sync.RWMutex{},
	}
}

func (jr *JobRegistry) AddJob(job JobInfo) error {
	jr.mu.Lock()
	defer jr.mu.Unlock()

	_, exists := jr.jobs[job.JobId]
	if !exists {
		newJob := JobInfo{
			JobId:           job.JobId,
			UserName:        job.UserName,
			Image:           job.Image,
			Command:         slices.Clone(job.Command),
			Cpu:             job.Cpu,
			Gpu:             job.Gpu,
			Ram:             job.Ram,
			Status:          job.Status,
			AssignedAgentId: job.AssignedAgentId,
			Epoch:           job.Epoch,
			CreatedAt:       job.CreatedAt,
		}
		jr.jobs[job.JobId] = newJob
		return nil
	}
	return fmt.Errorf("job already exists")

}

func (jr *JobRegistry) GetJob(jobId string) (JobInfo, bool) {
	jr.mu.RLock()
	defer jr.mu.RUnlock()
	job, exists := jr.jobs[jobId]
	newJob := JobInfo{
		JobId:           job.JobId,
		UserName:        job.UserName,
		Image:           job.Image,
		Command:         slices.Clone(job.Command),
		Cpu:             job.Cpu,
		Gpu:             job.Gpu,
		Ram:             job.Ram,
		Status:          job.Status,
		AssignedAgentId: job.AssignedAgentId,
		Epoch:           job.Epoch,
		CreatedAt:       job.CreatedAt,
	}
	return newJob, exists
}

func (jr *JobRegistry) ListJobs() []JobInfo {
	jr.mu.RLock()
	defer jr.mu.RUnlock()
	jobs := make([]JobInfo, 0, len(jr.jobs))
	for _, job := range jr.jobs {
		newJob := JobInfo{
			JobId:           job.JobId,
			UserName:        job.UserName,
			Image:           job.Image,
			Command:         slices.Clone(job.Command),
			Cpu:             job.Cpu,
			Gpu:             job.Gpu,
			Ram:             job.Ram,
			Status:          job.Status,
			AssignedAgentId: job.AssignedAgentId,
			Epoch:           job.Epoch,
			CreatedAt:       job.CreatedAt,
		}
		jobs = append(jobs, newJob)
	}
	return jobs
}
