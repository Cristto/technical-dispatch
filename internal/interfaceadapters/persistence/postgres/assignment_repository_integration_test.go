//go:build integration

package postgres

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	appassignment "github.com/Cristto/technical-dispatch/internal/application/assignment"
	appjob "github.com/Cristto/technical-dispatch/internal/application/job"
	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
	db "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	"github.com/Cristto/technical-dispatch/internal/runtime/dispatcher"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type assignmentIntegrationFixture struct {
	ctx                context.Context
	pool               *pgxpool.Pool
	technicianIDs      []string
	jobIDs             []string
	registerTechnician *apptechnician.RegisterTechnician
	updateAvailability *apptechnician.UpdateAvailability
	markUnavailable    *apptechnician.MarkUnavailable
	createJob          *appjob.CreateJob
	createJobFromEvent *appjob.CreateJobFromEvent
	getJob             *appjob.GetJob
	assignTechnicians  *appassignment.AssignTechnicians
}

// TestAssignTechniciansIntegration runs each UC03.1 scenario against an isolated PostgreSQL schema.
func TestAssignTechniciansIntegration(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T, *assignmentIntegrationFixture)
	}{
		{name: "assigns exactly the required technician count", run: testAssignsRequiredCount},
		{name: "selects the closest eligible technicians", run: testSelectsClosestTechnicians},
		{name: "excludes busy technicians", run: testExcludesBusyTechnicians},
		{name: "excludes technicians who do not accept jobs", run: testExcludesOptedOutTechnicians},
		{name: "leaves the job pending when technicians are insufficient", run: testInsufficientTechniciansLeaveJobPending},
		{name: "reassigns only missing technicians and preserves active assignments", run: testPartialReassignmentPreservesActiveAssignments},
		{name: "insufficient replacements preserve active assignments", run: testInsufficientReplacementsPreserveActiveAssignments},
		{name: "repeated assignment does not create duplicate rows", run: testRepeatedAssignmentIsIdempotent},
		{name: "rolls back all changes after a transaction failure", run: testAssignmentFailureRollsBack},
		{name: "concurrent jobs cannot reserve the same technician", run: testConcurrentJobsDoNotShareTechnician},
		{name: "skip locked selects another technician without waiting", run: testSkipLockedUsesAnotherTechnician},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newAssignmentIntegrationFixture(t)
			test.run(t, fixture)
		})
	}
}

// TestMarkTechnicianUnavailableIntegration verifies transactional technician outages.
func TestMarkTechnicianUnavailableIntegration(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T, *assignmentIntegrationFixture)
	}{
		{name: "releases active assignments and reopens affected jobs", run: testTechnicianOutage},
		{name: "repeated outage is idempotent", run: testRepeatedTechnicianOutage},
		{name: "concurrent outages are idempotent", run: testConcurrentTechnicianOutages},
		{name: "outage racing assignment leaves no unavailable active reservation", run: testTechnicianOutageRacesAssignment},
		{name: "completed and cancelled jobs stay terminal", run: testTechnicianOutageDoesNotReopenTerminalJobs},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newAssignmentIntegrationFixture(t)
			test.run(t, fixture)
		})
	}
}

// TestCreateJobFromEventIntegration verifies atomic and idempotent UC04.2 persistence.
func TestCreateJobFromEventIntegration(t *testing.T) {
	t.Run("duplicate delivery returns the original job", func(t *testing.T) {
		f := newAssignmentIntegrationFixture(t)
		first, err := f.createJobFromEvent.Execute(f.ctx, "job.events", "evt-duplicate", appjob.CreateJobInput{
			Latitude: 40.4, Longitude: -3.7, RequiredTechnicians: 2,
		})
		if err != nil {
			t.Fatalf("create job from event: %v", err)
		}
		second, err := f.createJobFromEvent.Execute(f.ctx, "job.events", "evt-duplicate", appjob.CreateJobInput{
			Latitude: 40.4, Longitude: -3.7, RequiredTechnicians: 2,
		})
		if err != nil {
			t.Fatalf("redeliver job event: %v", err)
		}
		if second.ID != first.ID {
			t.Fatalf("redelivered job ID = %s, want original %s", second.ID, first.ID)
		}
		assertProcessedEventCounts(t, f, 1, 1)
	})

	t.Run("concurrent duplicate deliveries create one job", func(t *testing.T) {
		f := newAssignmentIntegrationFixture(t)
		const deliveries = 12
		var wait sync.WaitGroup
		jobs := make(chan string, deliveries)
		errs := make(chan error, deliveries)
		for range deliveries {
			wait.Add(1)
			go func() {
				defer wait.Done()
				job, err := f.createJobFromEvent.Execute(f.ctx, "job.events", "evt-concurrent", appjob.CreateJobInput{
					Latitude: 40.4, Longitude: -3.7, RequiredTechnicians: 2,
				})
				if err != nil {
					errs <- err
					return
				}
				jobs <- job.ID
			}()
		}
		wait.Wait()
		close(jobs)
		close(errs)
		for err := range errs {
			t.Errorf("create concurrent duplicate: %v", err)
		}
		var originalID string
		for id := range jobs {
			if originalID == "" {
				originalID = id
			} else if id != originalID {
				t.Errorf("concurrent duplicate job ID = %s, want %s", id, originalID)
			}
		}
		assertProcessedEventCounts(t, f, 1, 1)
	})

	t.Run("marker failure rolls back job creation", func(t *testing.T) {
		f := newAssignmentIntegrationFixture(t)
		_, err := f.createJobFromEvent.Execute(f.ctx, strings.Repeat("t", 151), "evt-rollback", appjob.CreateJobInput{
			Latitude: 40.4, Longitude: -3.7, RequiredTechnicians: 1,
		})
		if err == nil {
			t.Fatal("CreateJobFromEvent() error = nil, want oversized topic failure")
		}
		assertProcessedEventCounts(t, f, 0, 0)
	})

	t.Run("created job is assigned through the dispatcher", func(t *testing.T) {
		f := newAssignmentIntegrationFixture(t)
		f.addTechnician(t, "UC04.2 dispatcher technician", 40.4, -3.7)
		jobDispatcher, err := dispatcher.New(
			f.assignTechnicians,
			dispatcher.Config{Workers: 1, QueueSize: 2},
			slog.New(slog.NewTextHandler(io.Discard, nil)),
		)
		if err != nil {
			t.Fatalf("create dispatcher: %v", err)
		}
		if err := jobDispatcher.Start(f.ctx); err != nil {
			t.Fatalf("start dispatcher: %v", err)
		}
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := jobDispatcher.Shutdown(shutdownCtx); err != nil {
				t.Errorf("stop dispatcher: %v", err)
			}
		}()

		created, err := f.createJobFromEvent.Execute(f.ctx, "job.events", "evt-dispatch", appjob.CreateJobInput{
			Latitude: 40.4, Longitude: -3.7, RequiredTechnicians: 1,
		})
		if err != nil {
			t.Fatalf("create job from event: %v", err)
		}
		if err := jobDispatcher.Submit(f.ctx, created.ID); err != nil {
			t.Fatalf("submit created job: %v", err)
		}

		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			assigned, err := f.getJob.Execute(f.ctx, appjob.GetJobInput{ID: created.ID})
			if err != nil {
				t.Fatalf("get dispatched job: %v", err)
			}
			if assigned.Status == "ASSIGNED" {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("created job was not assigned by UC03.1 before timeout")
	})
}

func assertProcessedEventCounts(t *testing.T, f *assignmentIntegrationFixture, wantJobs, wantEvents int) {
	t.Helper()
	var jobs, events int
	if err := f.pool.QueryRow(f.ctx, "SELECT count(*) FROM jobs").Scan(&jobs); err != nil {
		t.Fatalf("count jobs: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, "SELECT count(*) FROM processed_events").Scan(&events); err != nil {
		t.Fatalf("count processed events: %v", err)
	}
	if jobs != wantJobs || events != wantEvents {
		t.Fatalf("jobs = %d and processed events = %d, want %d and %d", jobs, events, wantJobs, wantEvents)
	}
}

// TestReassignmentThroughRecoveryAndDispatcherIntegration exercises the UC03.1–UC03.4 flow after a technician outage.
func TestReassignmentThroughRecoveryAndDispatcherIntegration(t *testing.T) {
	f := newAssignmentIntegrationFixture(t)

	jobDispatcher, err := dispatcher.New(
		f.assignTechnicians,
		dispatcher.Config{Workers: 1, QueueSize: 4},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	if err != nil {
		t.Fatalf("create dispatcher: %v", err)
	}
	if err := jobDispatcher.Start(f.ctx); err != nil {
		t.Fatalf("start dispatcher: %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := jobDispatcher.Shutdown(shutdownCtx); err != nil {
			t.Errorf("shut down dispatcher: %v", err)
		}
	})

	recoverPendingJobs, err := apprecovery.NewRecoverPendingJobs(
		NewJobRepository(f.pool, db.New(f.pool)),
		jobDispatcher,
		10,
	)
	if err != nil {
		t.Fatalf("create pending-job recovery: %v", err)
	}

	for i := 0; i < 5; i++ {
		f.addTechnician(t, fmt.Sprintf("dispatch-reassignment-tech-%d", i), float64(i+1)/100, 0)
	}
	jobID := f.addJob(t, 0, 0, 4)
	if err := jobDispatcher.Submit(f.ctx, jobID); err != nil {
		t.Fatalf("submit initial job: %v", err)
	}
	waitForJobStatus(t, f, jobID, "ASSIGNED")
	initialActive := f.activeTechnicians(t, jobID)
	assertReassignmentCounts(t, f, jobID, 4, 4)

	outageTechnicianID := initialActive[0]
	if _, err := f.markUnavailable.Execute(f.ctx, outageTechnicianID); err != nil {
		t.Fatalf("mark technician unavailable: %v", err)
	}
	assertJobStatus(t, f, jobID, "PENDING")
	assertIDsEqual(t, f.activeTechnicians(t, jobID), initialActive[1:])

	firstRecovery, err := recoverPendingJobs.Execute(f.ctx)
	if err != nil {
		t.Fatalf("recover pending job: %v", err)
	}
	if firstRecovery.Retrieved != 1 || firstRecovery.Submitted != 1 {
		t.Fatalf("first recovery result = %+v, want one retrieved and submitted", firstRecovery)
	}
	waitForJobStatus(t, f, jobID, "ASSIGNED")
	assertReassignmentCounts(t, f, jobID, 4, 5)
	activeAfterReassignment := f.activeTechnicians(t, jobID)
	for _, technicianID := range initialActive[1:] {
		if !containsID(activeAfterReassignment, technicianID) {
			t.Errorf("existing active technician %s was not preserved", technicianID)
		}
	}
	if containsID(activeAfterReassignment, outageTechnicianID) {
		t.Errorf("unavailable technician %s was assigned again", outageTechnicianID)
	}

	secondRecovery, err := recoverPendingJobs.Execute(f.ctx)
	if err != nil {
		t.Fatalf("repeat pending-job recovery: %v", err)
	}
	if secondRecovery.Retrieved != 0 || secondRecovery.Submitted != 0 {
		t.Fatalf("second recovery result = %+v, want no pending jobs", secondRecovery)
	}
	assertReassignmentCounts(t, f, jobID, 4, 5)
}

func waitForJobStatus(t *testing.T, f *assignmentIntegrationFixture, jobID, expected string) {
	t.Helper()
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		job, err := f.getJob.Execute(f.ctx, appjob.GetJobInput{ID: jobID})
		if err != nil {
			t.Fatalf("get job while waiting for %s: %v", expected, err)
		}
		if job.Status == expected {
			return
		}
		select {
		case <-f.ctx.Done():
			t.Fatalf("context ended waiting for job status %s: %v", expected, f.ctx.Err())
		case <-timer.C:
			t.Fatalf("job status stayed %s while waiting for %s", job.Status, expected)
		case <-ticker.C:
		}
	}
}

func assertReassignmentCounts(t *testing.T, f *assignmentIntegrationFixture, jobID string, active, history int) {
	t.Helper()
	if got := len(f.activeTechnicians(t, jobID)); got != active {
		t.Fatalf("active assignment count = %d, want %d", got, active)
	}
	if got := f.assignmentCount(t, jobID); got != history {
		t.Fatalf("assignment history count = %d, want %d", got, history)
	}
}

// newAssignmentIntegrationFixture creates a temporary schema, applies project migrations, and wires the use cases.
func newAssignmentIntegrationFixture(t *testing.T) *assignmentIntegrationFixture {
	t.Helper()

	databaseURL, err := integrationDatabaseURL(t)
	if err != nil {
		t.Fatalf("load DATABASE_URL: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	adminConn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to integration database: %v", err)
	}

	var randomBytes [12]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		_ = adminConn.Close(context.Background())
		t.Fatalf("generate isolated schema name: %v", err)
	}
	schema := "uc031_" + hex.EncodeToString(randomBytes[:])
	if _, err := adminConn.Exec(ctx, "CREATE SCHEMA "+(pgx.Identifier{schema}).Sanitize()); err != nil {
		_ = adminConn.Close(context.Background())
		t.Fatalf("create isolated schema: %v", err)
	}

	var pool *pgxpool.Pool
	t.Cleanup(func() {
		if pool != nil {
			pool.Close()
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := adminConn.Exec(cleanupCtx, "DROP SCHEMA "+(pgx.Identifier{schema}).Sanitize()+" CASCADE"); err != nil {
			t.Errorf("drop isolated schema: %v", err)
		}
		if err := adminConn.Close(cleanupCtx); err != nil {
			t.Errorf("close integration database connection: %v", err)
		}
	})

	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("parse integration database URL: %v", err)
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema
	poolConfig.MaxConns = 8
	pool, err = pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("create isolated integration pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping isolated integration pool: %v", err)
	}
	applyProjectMigrations(t, ctx, pool)

	queries := db.New(pool)
	technicianRepository := NewTechnicianRepository(pool, queries)
	jobRepository := NewJobRepository(pool, queries)
	assignmentRepository := NewAssignmentRepository(pool, queries)

	return &assignmentIntegrationFixture{
		ctx:  ctx,
		pool: pool,
		// This fixture exercises assignment persistence; it does not start UC03.3's scheduler.
		registerTechnician: apptechnician.NewRegisterTechnician(technicianRepository, nil),
		updateAvailability: apptechnician.NewUpdateAvailability(technicianRepository, nil),
		markUnavailable:    apptechnician.NewMarkUnavailable(technicianRepository),
		createJob:          appjob.NewCreateJob(jobRepository),
		createJobFromEvent: appjob.NewCreateJobFromEvent(jobRepository),
		getJob:             appjob.NewGetJob(jobRepository),
		assignTechnicians:  appassignment.NewAssignTechnicians(assignmentRepository),
	}
}

// integrationDatabaseURL reads DATABASE_URL from the environment or the project root .env file.
func integrationDatabaseURL(t *testing.T) (string, error) {
	t.Helper()
	if value := strings.TrimSpace(os.Getenv("DATABASE_URL")); value != "" {
		return value, nil
	}

	envFile, err := os.Open(filepath.Join(projectRoot(t), ".env"))
	if err != nil {
		return "", fmt.Errorf("open project .env: %w", err)
	}
	defer envFile.Close()

	scanner := bufio.NewScanner(envFile)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != "DATABASE_URL" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if value == "" {
			return "", fmt.Errorf("DATABASE_URL is empty in project .env")
		}
		return value, nil
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read project .env: %w", err)
	}
	return "", fmt.Errorf("DATABASE_URL is not set in the environment or project .env")
}

// projectRoot resolves the repository root from this test source file's location.
func projectRoot(t *testing.T) string {
	t.Helper()
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve integration test source path")
	}
	return filepath.Join(filepath.Dir(sourceFile), "..", "..", "..", "..")
}

// applyProjectMigrations applies each migration's up section to the fixture schema.
func applyProjectMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	migrationsDir := filepath.Join(projectRoot(t), "sql", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		t.Fatalf("read project migrations: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		migrationPath := filepath.Join(migrationsDir, entry.Name())
		contents, err := os.ReadFile(migrationPath)
		if err != nil {
			t.Fatalf("read migration %s: %v", entry.Name(), err)
		}
		up, _, found := strings.Cut(string(contents), "-- migrate:down")
		if !found {
			t.Fatalf("migration %s has no down section", entry.Name())
		}
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("apply migration %s: %v", entry.Name(), err)
		}
	}
}

// addTechnician registers a fixture technician through the UC01 application use case.
func (f *assignmentIntegrationFixture) addTechnician(t *testing.T, name string, latitude, longitude float64) string {
	t.Helper()
	technician, err := f.registerTechnician.Execute(f.ctx, apptechnician.RegisterTechnicianInput{
		Name:      name,
		Latitude:  latitude,
		Longitude: longitude,
	})
	if err != nil {
		t.Fatalf("register technician: %v", err)
	}
	f.technicianIDs = append(f.technicianIDs, technician.ID)
	return technician.ID
}

// addJob creates a fixture job through the UC02 application use case.
func (f *assignmentIntegrationFixture) addJob(t *testing.T, latitude, longitude float64, required int) string {
	t.Helper()
	job, err := f.createJob.Execute(f.ctx, appjob.CreateJobInput{
		Latitude:            latitude,
		Longitude:           longitude,
		RequiredTechnicians: required,
	})
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	f.jobIDs = append(f.jobIDs, job.ID)
	return job.ID
}

// assign runs UC03.1 for a fixture job and returns its resulting status.
func (f *assignmentIntegrationFixture) assign(t *testing.T, jobID string) string {
	t.Helper()
	job, err := f.assignTechnicians.Execute(f.ctx, appassignment.AssignTechniciansInput{JobID: jobID})
	if err != nil {
		t.Fatalf("assign technicians: %v", err)
	}
	return job.Status
}

// activeTechnicians returns the technician IDs with active assignments for a job.
func (f *assignmentIntegrationFixture) activeTechnicians(t *testing.T, jobID string) []string {
	t.Helper()
	rows, err := f.pool.Query(f.ctx,
		"SELECT technician_id::text FROM assignments WHERE job_id = $1 AND released_at IS NULL ORDER BY technician_id",
		jobID,
	)
	if err != nil {
		t.Fatalf("query active assignments: %v", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan active technician ID: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read active assignments: %v", err)
	}
	return ids
}

// assignmentCount returns all assignment rows recorded for a job.
func (f *assignmentIntegrationFixture) assignmentCount(t *testing.T, jobID string) int {
	t.Helper()
	var count int
	if err := f.pool.QueryRow(f.ctx, "SELECT count(*) FROM assignments WHERE job_id = $1", jobID).Scan(&count); err != nil {
		t.Fatalf("count assignments: %v", err)
	}
	return count
}

// technicianStatus reads a technician's persisted operational status.
func (f *assignmentIntegrationFixture) technicianStatus(t *testing.T, technicianID string) string {
	t.Helper()
	var status string
	if err := f.pool.QueryRow(f.ctx, "SELECT status FROM technicians WHERE id = $1", technicianID).Scan(&status); err != nil {
		t.Fatalf("read technician status: %v", err)
	}
	return status
}

// activeAssignmentsForTechnician counts active reservations held by a technician.
func (f *assignmentIntegrationFixture) activeAssignmentsForTechnician(t *testing.T, technicianID string) int {
	t.Helper()
	var count int
	if err := f.pool.QueryRow(f.ctx,
		"SELECT count(*) FROM assignments WHERE technician_id = $1 AND released_at IS NULL",
		technicianID,
	).Scan(&count); err != nil {
		t.Fatalf("count active assignments for technician: %v", err)
	}
	return count
}

// assertJobStatus checks a job's persisted status through the UC02 retrieval use case.
func assertJobStatus(t *testing.T, f *assignmentIntegrationFixture, jobID, expected string) {
	t.Helper()
	job, err := f.getJob.Execute(f.ctx, appjob.GetJobInput{ID: jobID})
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	if job.Status != expected {
		t.Errorf("job status = %q, want %q", job.Status, expected)
	}
}

// assertIDsEqual compares technician ID sets without depending on their order.
func assertIDsEqual(t *testing.T, got, want []string) {
	t.Helper()
	got = append([]string(nil), got...)
	want = append([]string(nil), want...)
	sort.Strings(got)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("technician IDs = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("technician IDs = %v, want %v", got, want)
		}
	}
}

// testAssignsRequiredCount verifies that a job requiring three technicians gets exactly three.
func testAssignsRequiredCount(t *testing.T, f *assignmentIntegrationFixture) {
	for i := 0; i < 4; i++ {
		f.addTechnician(t, fmt.Sprintf("count-tech-%d", i), float64(i+1)/100, 0)
	}
	jobID := f.addJob(t, 0, 0, 3)

	if status := f.assign(t, jobID); status != "ASSIGNED" {
		t.Fatalf("job status = %q, want ASSIGNED", status)
	}
	assertJobStatus(t, f, jobID, "ASSIGNED")
	if got := len(f.activeTechnicians(t, jobID)); got != 3 {
		t.Fatalf("active assignment count = %d, want 3", got)
	}
}

// testSelectsClosestTechnicians verifies that assignments go to the nearest eligible technicians.
func testSelectsClosestTechnicians(t *testing.T, f *assignmentIntegrationFixture) {
	nearest := f.addTechnician(t, "nearest", 0.01, 0)
	secondNearest := f.addTechnician(t, "second-nearest", 0.02, 0)
	f.addTechnician(t, "farther", 0.1, 0)
	f.addTechnician(t, "farthest", 0.2, 0)
	jobID := f.addJob(t, 0, 0, 2)

	f.assign(t, jobID)
	assertIDsEqual(t, f.activeTechnicians(t, jobID), []string{nearest, secondNearest})
}

// testExcludesBusyTechnicians verifies that a technician assigned to another job is not selected again.
func testExcludesBusyTechnicians(t *testing.T, f *assignmentIntegrationFixture) {
	busyTechnician := f.addTechnician(t, "becomes-busy", 0.01, 0)
	availableTechnician := f.addTechnician(t, "stays-available", 0.02, 0)
	firstJob := f.addJob(t, 0, 0, 1)
	f.assign(t, firstJob)
	if got := f.technicianStatus(t, busyTechnician); got != "BUSY" {
		t.Fatalf("technician status = %q, want BUSY", got)
	}

	secondJob := f.addJob(t, 0, 0, 1)
	f.assign(t, secondJob)
	assertIDsEqual(t, f.activeTechnicians(t, secondJob), []string{availableTechnician})
}

// testExcludesOptedOutTechnicians verifies that technicians who stop accepting work are not selected.
func testExcludesOptedOutTechnicians(t *testing.T, f *assignmentIntegrationFixture) {
	optedOut := f.addTechnician(t, "opted-out", 0.01, 0)
	eligible := f.addTechnician(t, "eligible", 0.02, 0)
	if _, err := f.updateAvailability.Execute(f.ctx, optedOut, apptechnician.UpdateAvailabilityInput{AcceptingJobs: false}); err != nil {
		t.Fatalf("disable technician availability: %v", err)
	}
	jobID := f.addJob(t, 0, 0, 1)

	f.assign(t, jobID)
	assertIDsEqual(t, f.activeTechnicians(t, jobID), []string{eligible})
	if got := f.technicianStatus(t, optedOut); got != "UNAVAILABLE" {
		t.Errorf("opted-out technician status = %q, want UNAVAILABLE", got)
	}
}

// testInsufficientTechniciansLeaveJobPending verifies that short staffing creates no partial assignment.
func testInsufficientTechniciansLeaveJobPending(t *testing.T, f *assignmentIntegrationFixture) {
	technicianA := f.addTechnician(t, "insufficient-a", 0.01, 0)
	technicianB := f.addTechnician(t, "insufficient-b", 0.02, 0)
	jobID := f.addJob(t, 0, 0, 3)

	if status := f.assign(t, jobID); status != "PENDING" {
		t.Fatalf("job status = %q, want PENDING", status)
	}
	assertJobStatus(t, f, jobID, "PENDING")
	if got := len(f.activeTechnicians(t, jobID)); got != 0 {
		t.Fatalf("active assignment count = %d, want 0", got)
	}
	if got := f.technicianStatus(t, technicianA); got != "AVAILABLE" {
		t.Errorf("technician A status = %q, want AVAILABLE", got)
	}
	if got := f.technicianStatus(t, technicianB); got != "AVAILABLE" {
		t.Errorf("technician B status = %q, want AVAILABLE", got)
	}
}

// testPartialReassignmentPreservesActiveAssignments verifies UC03.1 fills only the vacant slots.
func testPartialReassignmentPreservesActiveAssignments(t *testing.T, f *assignmentIntegrationFixture) {
	for i := 0; i < 5; i++ {
		f.addTechnician(t, fmt.Sprintf("partial-tech-%d", i), float64(i+1)/100, 0)
	}
	jobID := f.addJob(t, 0, 0, 4)
	if status := f.assign(t, jobID); status != "ASSIGNED" {
		t.Fatalf("initial job status = %q, want ASSIGNED", status)
	}
	previouslyAssigned := f.activeTechnicians(t, jobID)

	// Model UC03.4's eventual persisted state: one reservation is released and
	// the job is pending while the other technicians remain active.
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE assignments
		SET released_at = NOW(), release_reason = 'REASSIGNED'
		WHERE job_id = $1 AND technician_id = $2`, jobID, previouslyAssigned[0]); err != nil {
		t.Fatalf("release one assignment: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE technicians SET status = 'AVAILABLE', updated_at = NOW() WHERE id = $1`, previouslyAssigned[0]); err != nil {
		t.Fatalf("release technician: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE jobs SET status = 'PENDING', updated_at = NOW() WHERE id = $1`, jobID); err != nil {
		t.Fatalf("return job to pending: %v", err)
	}

	if status := f.assign(t, jobID); status != "ASSIGNED" {
		t.Fatalf("reassigned job status = %q, want ASSIGNED", status)
	}
	active := f.activeTechnicians(t, jobID)
	if len(active) != 4 {
		t.Fatalf("active assignment count = %d, want 4", len(active))
	}
	for _, technicianID := range previouslyAssigned[1:] {
		if !containsID(active, technicianID) {
			t.Errorf("previous active technician %s was not preserved", technicianID)
		}
	}
	if got := f.assignmentCount(t, jobID); got != 5 {
		t.Errorf("assignment history row count = %d, want 5", got)
	}
}

// testInsufficientReplacementsPreserveActiveAssignments verifies a short replacement pool is a no-op.
func testInsufficientReplacementsPreserveActiveAssignments(t *testing.T, f *assignmentIntegrationFixture) {
	for i := 0; i < 3; i++ {
		f.addTechnician(t, fmt.Sprintf("shortage-tech-%d", i), float64(i+1)/100, 0)
	}
	jobID := f.addJob(t, 0, 0, 3)
	if status := f.assign(t, jobID); status != "ASSIGNED" {
		t.Fatalf("initial job status = %q, want ASSIGNED", status)
	}
	previouslyAssigned := f.activeTechnicians(t, jobID)
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE assignments
		SET released_at = NOW(), release_reason = 'REASSIGNED'
		WHERE job_id = $1 AND technician_id = $2`, jobID, previouslyAssigned[0]); err != nil {
		t.Fatalf("release one assignment: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE technicians SET status = 'UNAVAILABLE', updated_at = NOW() WHERE id = $1`, previouslyAssigned[0]); err != nil {
		t.Fatalf("make technician unavailable: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, `UPDATE jobs SET status = 'PENDING', updated_at = NOW() WHERE id = $1`, jobID); err != nil {
		t.Fatalf("return job to pending: %v", err)
	}

	if status := f.assign(t, jobID); status != "PENDING" {
		t.Fatalf("job status = %q, want PENDING", status)
	}
	assertIDsEqual(t, f.activeTechnicians(t, jobID), previouslyAssigned[1:])
	if got := f.assignmentCount(t, jobID); got != 3 {
		t.Errorf("assignment history row count = %d, want 3", got)
	}
}

func containsID(ids []string, id string) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}
	return false
}

func testTechnicianOutage(t *testing.T, f *assignmentIntegrationFixture) {
	for i := 0; i < 3; i++ {
		f.addTechnician(t, fmt.Sprintf("outage-tech-%d", i), float64(i+1)/100, 0)
	}
	jobID := f.addJob(t, 0, 0, 2)
	if status := f.assign(t, jobID); status != "ASSIGNED" {
		t.Fatalf("initial job status = %q, want ASSIGNED", status)
	}
	activeBefore := f.activeTechnicians(t, jobID)
	outageID := activeBefore[0]

	updated, err := f.markUnavailable.Execute(f.ctx, outageID)
	if err != nil {
		t.Fatalf("mark technician unavailable: %v", err)
	}
	if updated.Status != "UNAVAILABLE" || updated.AcceptingJobs {
		t.Errorf("technician state = (%q, %t), want (UNAVAILABLE, false)", updated.Status, updated.AcceptingJobs)
	}
	if got := f.technicianStatus(t, outageID); got != "UNAVAILABLE" {
		t.Errorf("persisted technician status = %q, want UNAVAILABLE", got)
	}
	if got := f.activeAssignmentsForTechnician(t, outageID); got != 0 {
		t.Errorf("active assignments for unavailable technician = %d, want 0", got)
	}
	assertJobStatus(t, f, jobID, "PENDING")
	assertIDsEqual(t, f.activeTechnicians(t, jobID), activeBefore[1:])
	if got := f.assignmentCount(t, jobID); got != 2 {
		t.Errorf("assignment history row count = %d, want 2", got)
	}
	var releaseReason string
	if err := f.pool.QueryRow(f.ctx, `
		SELECT release_reason FROM assignments
		WHERE job_id = $1 AND technician_id = $2`, jobID, outageID).Scan(&releaseReason); err != nil {
		t.Fatalf("read outage release reason: %v", err)
	}
	if releaseReason != "INTERRUPTED" {
		t.Errorf("release reason = %q, want INTERRUPTED", releaseReason)
	}
}

func testRepeatedTechnicianOutage(t *testing.T, f *assignmentIntegrationFixture) {
	technicianID := f.addTechnician(t, "repeat-outage-tech", 0, 0)
	jobID := f.addJob(t, 0, 0, 1)
	f.assign(t, jobID)
	for i := 0; i < 2; i++ {
		if _, err := f.markUnavailable.Execute(f.ctx, technicianID); err != nil {
			t.Fatalf("outage attempt %d: %v", i+1, err)
		}
	}
	if got := f.assignmentCount(t, jobID); got != 1 {
		t.Errorf("assignment history row count after retry = %d, want 1", got)
	}
	if got := f.activeAssignmentsForTechnician(t, technicianID); got != 0 {
		t.Errorf("active assignments after retry = %d, want 0", got)
	}
	assertJobStatus(t, f, jobID, "PENDING")
}

func testConcurrentTechnicianOutages(t *testing.T, f *assignmentIntegrationFixture) {
	technicianID := f.addTechnician(t, "concurrent-outage-tech", 0, 0)
	jobID := f.addJob(t, 0, 0, 1)
	f.assign(t, jobID)

	const calls = 5
	start := make(chan struct{})
	errs := make(chan error, calls)
	var wait sync.WaitGroup
	for i := 0; i < calls; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			_, err := f.markUnavailable.Execute(f.ctx, technicianID)
			errs <- err
		}()
	}
	close(start)
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent outage: %v", err)
		}
	}
	if got := f.assignmentCount(t, jobID); got != 1 {
		t.Errorf("assignment history row count = %d, want 1", got)
	}
	if got := f.activeAssignmentsForTechnician(t, technicianID); got != 0 {
		t.Errorf("active assignments after concurrent outage = %d, want 0", got)
	}
	assertJobStatus(t, f, jobID, "PENDING")
}

func testTechnicianOutageRacesAssignment(t *testing.T, f *assignmentIntegrationFixture) {
	technicianID := f.addTechnician(t, "racing-outage-tech", 0, 0)
	jobID := f.addJob(t, 0, 0, 1)
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		<-start
		_, err := f.assignTechnicians.Execute(f.ctx, appassignment.AssignTechniciansInput{JobID: jobID})
		errs <- err
	}()
	go func() {
		defer wait.Done()
		<-start
		_, err := f.markUnavailable.Execute(f.ctx, technicianID)
		errs <- err
	}()
	close(start)
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent assignment/outage: %v", err)
		}
	}
	if got := f.technicianStatus(t, technicianID); got != "UNAVAILABLE" {
		t.Fatalf("technician status = %q, want UNAVAILABLE", got)
	}
	if got := f.activeAssignmentsForTechnician(t, technicianID); got != 0 {
		t.Fatalf("active assignments for unavailable technician = %d, want 0", got)
	}
	assertJobStatus(t, f, jobID, "PENDING")
}

func testTechnicianOutageDoesNotReopenTerminalJobs(t *testing.T, f *assignmentIntegrationFixture) {
	for _, status := range []string{"COMPLETED", "CANCELLED"} {
		t.Run(status, func(t *testing.T) {
			technicianID := f.addTechnician(t, "terminal-outage-"+status, 0, 0)
			jobID := f.addJob(t, 0, 0, 1)
			f.assign(t, jobID)
			if _, err := f.pool.Exec(f.ctx, `UPDATE jobs SET status = $2 WHERE id = $1`, jobID, status); err != nil {
				t.Fatalf("set terminal job status: %v", err)
			}
			if _, err := f.markUnavailable.Execute(f.ctx, technicianID); err != nil {
				t.Fatalf("mark technician unavailable: %v", err)
			}
			assertJobStatus(t, f, jobID, status)
			if got := f.activeAssignmentsForTechnician(t, technicianID); got != 0 {
				t.Errorf("active assignments for unavailable technician = %d, want 0", got)
			}
		})
	}
}

// testRepeatedAssignmentIsIdempotent verifies that retrying an assigned job creates no duplicate rows.
func testRepeatedAssignmentIsIdempotent(t *testing.T, f *assignmentIntegrationFixture) {
	f.addTechnician(t, "duplicate-a", 0.01, 0)
	f.addTechnician(t, "duplicate-b", 0.02, 0)
	jobID := f.addJob(t, 0, 0, 2)

	f.assign(t, jobID)
	if status := f.assign(t, jobID); status != "ASSIGNED" {
		t.Fatalf("second assignment status = %q, want ASSIGNED", status)
	}
	if got := f.assignmentCount(t, jobID); got != 2 {
		t.Fatalf("assignment row count after retry = %d, want 2", got)
	}
}

// testAssignmentFailureRollsBack verifies that a database error restores all reservation state.
func testAssignmentFailureRollsBack(t *testing.T, f *assignmentIntegrationFixture) {
	f.addTechnician(t, "rollback-first", 0.01, 0)
	secondTechnician := f.addTechnician(t, "rollback-fails", 0.02, 0)
	jobID := f.addJob(t, 0, 0, 2)
	installBusyUpdateFailure(t, f, secondTechnician)

	_, err := f.assignTechnicians.Execute(f.ctx, appassignment.AssignTechniciansInput{JobID: jobID})
	if err == nil {
		t.Fatal("assignment error = nil, want injected PostgreSQL failure")
	}
	assertJobStatus(t, f, jobID, "PENDING")
	if got := f.assignmentCount(t, jobID); got != 0 {
		t.Fatalf("assignment row count after rollback = %d, want 0", got)
	}
	for _, technicianID := range f.technicianIDs {
		if got := f.technicianStatus(t, technicianID); got != "AVAILABLE" {
			t.Errorf("technician %s status after rollback = %q, want AVAILABLE", technicianID, got)
		}
	}
}

// installBusyUpdateFailure adds a trigger that fails when the selected technician is marked busy.
func installBusyUpdateFailure(t *testing.T, f *assignmentIntegrationFixture, technicianID string) {
	t.Helper()

	var suffix string
	if err := f.pool.QueryRow(f.ctx, "SELECT replace(gen_random_uuid()::text, '-', '')").Scan(&suffix); err != nil {
		t.Fatalf("generate trigger name: %v", err)
	}
	functionName := "uc031_fail_" + suffix
	triggerName := "uc031_trigger_" + suffix
	functionSQL := fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $body$
BEGIN
    IF NEW.id = TG_ARGV[0]::uuid AND NEW.status = 'BUSY' THEN
        RAISE EXCEPTION 'injected UC03.1 integration failure';
    END IF;
    RETURN NEW;
END;
$body$`, pgx.Identifier{functionName}.Sanitize())
	triggerSQL := fmt.Sprintf(
		"CREATE TRIGGER %s BEFORE UPDATE OF status ON technicians FOR EACH ROW EXECUTE FUNCTION %s('%s')",
		pgx.Identifier{triggerName}.Sanitize(),
		pgx.Identifier{functionName}.Sanitize(),
		technicianID,
	)

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = f.pool.Exec(cleanupCtx, "DROP TRIGGER IF EXISTS "+pgx.Identifier{triggerName}.Sanitize()+" ON technicians")
		_, _ = f.pool.Exec(cleanupCtx, "DROP FUNCTION IF EXISTS "+pgx.Identifier{functionName}.Sanitize()+"()")
	})
	if _, err := f.pool.Exec(f.ctx, functionSQL); err != nil {
		t.Fatalf("create failure trigger function: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, triggerSQL); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
}

// testConcurrentJobsDoNotShareTechnician verifies that simultaneous assignments cannot reserve one technician twice.
func testConcurrentJobsDoNotShareTechnician(t *testing.T, f *assignmentIntegrationFixture) {
	technicianID := f.addTechnician(t, "concurrent-only-tech", 0.01, 0)
	jobA := f.addJob(t, 0, 0, 1)
	jobB := f.addJob(t, 0, 0, 1)

	start := make(chan struct{})
	type result struct {
		jobID  string
		status string
		err    error
	}
	results := make(chan result, 2)
	var workers sync.WaitGroup
	for _, jobID := range []string{jobA, jobB} {
		workers.Add(1)
		go func(jobID string) {
			defer workers.Done()
			<-start
			job, err := f.assignTechnicians.Execute(f.ctx, appassignment.AssignTechniciansInput{JobID: jobID})
			results <- result{jobID: jobID, status: job.Status, err: err}
		}(jobID)
	}
	close(start)
	workers.Wait()
	close(results)

	assigned, pending := 0, 0
	for result := range results {
		if result.err != nil {
			t.Errorf("assign job %s: %v", result.jobID, result.err)
			continue
		}
		switch result.status {
		case "ASSIGNED":
			assigned++
		case "PENDING":
			pending++
		default:
			t.Errorf("job %s status = %q, want ASSIGNED or PENDING", result.jobID, result.status)
		}
	}
	if assigned != 1 || pending != 1 {
		t.Fatalf("assigned jobs = %d and pending jobs = %d, want one of each", assigned, pending)
	}
	if got := f.activeAssignmentsForTechnician(t, technicianID); got != 1 {
		t.Fatalf("active assignments for the technician = %d, want 1", got)
	}
}

// testSkipLockedUsesAnotherTechnician verifies that a locked nearest candidate is skipped without blocking assignment.
func testSkipLockedUsesAnotherTechnician(t *testing.T, f *assignmentIntegrationFixture) {
	near := f.addTechnician(t, "locked-near", 0.01, 0)
	far := f.addTechnician(t, "unlocked-far", 0.05, 0)
	jobID := f.addJob(t, 0, 0, 1)

	lockTx, err := f.pool.Begin(f.ctx)
	if err != nil {
		t.Fatalf("begin technician lock transaction: %v", err)
	}
	t.Cleanup(func() { _ = lockTx.Rollback(context.Background()) })
	var lockedID string
	if err := lockTx.QueryRow(f.ctx, "SELECT id::text FROM technicians WHERE id = $1 FOR UPDATE", near).Scan(&lockedID); err != nil {
		t.Fatalf("lock nearest technician: %v", err)
	}

	assignCtx, cancel := context.WithTimeout(f.ctx, 5*time.Second)
	defer cancel()
	job, err := f.assignTechnicians.Execute(assignCtx, appassignment.AssignTechniciansInput{JobID: jobID})
	if err != nil {
		t.Fatalf("assign while nearest technician is locked: %v", err)
	}
	if job.Status != "ASSIGNED" {
		t.Fatalf("job status = %q, want ASSIGNED", job.Status)
	}
	assertIDsEqual(t, f.activeTechnicians(t, jobID), []string{far})
	if got := f.technicianStatus(t, near); got != "AVAILABLE" {
		t.Errorf("locked technician status = %q, want AVAILABLE", got)
	}
}
