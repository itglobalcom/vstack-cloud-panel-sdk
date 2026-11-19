package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	sdk "github.com/itglobalcom/vstack-cloud-panel-sdk"
	"github.com/itglobalcom/vstack-cloud-panel-sdk/entities"
)

func cloneLocation() string {
	if loc := os.Getenv("CLONE_LOCATION"); loc != "" {
		return loc
	}
	return "kz"
}

func cloneImageID() string {
	if image := os.Getenv("CLONE_IMAGE_ID"); image != "" {
		return image
	}
	return "Debian-12-X64"
}

// deleteServerRetrying repeats the deletion until it is accepted: the source of
// a clone is refused deletion until the platform has finished deleting the clone.
func deleteServerRetrying(ctx context.Context, client *sdk.CloudClient, serverID string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		err := client.DeleteServer(ctx, serverID)
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return err
		}
		log.Printf("  Server %s is not deleted yet (%v), retrying in 15s...", serverID, err)
		time.Sleep(15 * time.Second)
	}
}

func runServerCloneExample(ctx context.Context, client *sdk.CloudClient) {
	fmt.Println("=== Server Clone Example ===")

	location := cloneLocation()
	imageID := cloneImageID()

	var sourceID, cloneID string

	cleanup := func() {
		fmt.Println("\n=== Cleanup ===")
		if cloneID != "" {
			if err := client.DeleteServer(ctx, cloneID); err != nil {
				log.Printf("⚠ Failed to delete clone %s: %v", cloneID, err)
			} else {
				fmt.Printf("✓ Clone %s deleted\n", cloneID)
			}
		}
		if sourceID != "" {
			if err := deleteServerRetrying(ctx, client, sourceID, 10*time.Minute); err != nil {
				log.Printf("⚠ Failed to delete source server %s: %v", sourceID, err)
			} else {
				fmt.Printf("✓ Source server %s deleted\n", sourceID)
			}
		}
	}

	fail := func(format string, args ...any) {
		log.Printf("[FATAL] "+format, args...)
		cleanup()
		os.Exit(1)
	}

	// 1. Order the source server
	fmt.Printf("\n=== Step 1: Creating source server in %s (image %s) ===\n", location, imageID)
	source, err := client.CreateServerAndWait(ctx, &entities.CreateServerRequest{
		Name:       "test-clone-source",
		LocationID: location,
		ImageID:    imageID,
		CPU:        1,
		RamMB:      1024,
		Volumes: []entities.VolumeSpec{
			{
				Name:   "boot",
				SizeMB: 25600,
			},
		},
		Networks: []entities.NetworkSpec{
			{
				BandwidthMbps: 100,
			},
		},
		Tags: []string{"test", "clone-demo"},
	})
	if err != nil {
		fail("Failed to create source server: %v", err)
	}
	sourceID = source.ID
	fmt.Printf("✓ Source server created: ID=%s, Name=%s\n", source.ID, source.Name)

	// 2. Only a stopped server can be cloned
	fmt.Println("\n=== Step 2: Shutting down the source server ===")
	source, err = client.ShutdownServerAndWait(ctx, sourceID)
	if err != nil {
		fail("Failed to shut down server %s: %v", sourceID, err)
	}
	fmt.Printf("✓ Source server stopped. Power status: %v\n", source.IsPoweredOn())

	// 3. Clone it
	fmt.Println("\n=== Step 3: Cloning the source server ===")
	clone, err := client.CloneServerAndWait(ctx, sourceID, &entities.CloneServerRequest{
		Name: "test-clone",
	})
	if err != nil {
		fail("Failed to clone server %s: %v", sourceID, err)
	}
	cloneID = clone.ID
	fmt.Printf("✓ Clone created: ID=%s, Name=%s, State=%s, Power: %v\n",
		clone.ID, clone.Name, clone.State, clone.IsPoweredOn())
	fmt.Printf("  Resources: %d CPU, %d MB RAM\n", clone.CPU, clone.RamMB)

	cleanup()
}
