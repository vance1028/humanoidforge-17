package integration

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"personal-robot-control/internal/repository"
	"personal-robot-control/internal/service"
	"personal-robot-control/internal/worker"
)

func TestAssignmentWorkerLeavesEndedAssignmentsQueued(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertStaffMember(t, ctx, pool, "robot_operator")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool))
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateMissionRequest{Code: "ENDED-PLAN", Name: "Ended", Timezone: "UTC", StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: operator, RobotUnits: []repository.RobotUnitInput{{Code: "ENDED-SITE", RoomLabel: "A", RequiredTasks: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(mission.Mission.ID, mission.RobotUnitIDs[0], operator, now.Add(-2*time.Hour), now.Add(-time.Hour))
	if err := repository.NewPostgres(pool).CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_ = worker.NewAssignmentWorker(repository.NewPostgres(pool), time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)), nil).Run(runCtx)
	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM assignments WHERE id=$1", assignment.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "queued" {
		t.Fatalf("status=%s", status)
	}
}
