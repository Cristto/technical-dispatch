package recovery

// PendingJobNotifier requests a fresh pending-job scan after an operation may
// have changed technician availability. Notifications carry no job payload.
type PendingJobNotifier interface {
	NotifyPendingJobs()
}
