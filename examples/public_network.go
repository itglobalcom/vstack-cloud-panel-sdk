package main

import (
	"context"
	"fmt"
	"log"
	"os"

	sdk "github.com/itglobalcom/vstack-cloud-panel-sdk"
	"github.com/itglobalcom/vstack-cloud-panel-sdk/entities"
)

func publicNetworkLocation() string {
	if loc := os.Getenv("PUBLIC_NETWORK_LOCATION"); loc != "" {
		return loc
	}
	return "kz"
}

func runPublicNetworkExample(ctx context.Context, client *sdk.CloudClient) {
	fmt.Println("=== Public Network Operations Example ===")

	locationID := publicNetworkLocation()

	fmt.Println("\n=== Reading the public network pool of the location ===")
	locations, err := client.GetLocations(ctx)
	if err != nil {
		log.Fatalf("Failed to get locations: %v", err)
	}
	var location *entities.Location
	for i := range locations {
		if locations[i].ID == locationID {
			location = &locations[i]
		}
	}
	if location == nil {
		log.Fatalf("Location %s not found", locationID)
	}
	fmt.Printf("Location %s: multiple IPs %v, at most %d IPv4 per NIC\n",
		location.ID, location.MultipleIPs, location.MaxIPv4PerNIC)
	var pick *entities.PublicNetworkPoolItem
	for i, item := range location.PublicNetworkPool {
		fmt.Printf("  /%d on cluster type %d: %d free\n", item.PrefixLength, item.ClusterTypeID, item.Free)
		if pick == nil && item.Free > 0 {
			pick = &location.PublicNetworkPool[i]
		}
	}
	if pick == nil {
		fmt.Println("No free public network in the pool, nothing to create")
		return
	}

	fmt.Println("\n=== Creating a public network ===")
	network, err := client.CreatePublicNetworkAndWait(ctx, &entities.CreatePublicNetworkRequest{
		LocationID:    locationID,
		PrefixLength:  pick.PrefixLength,
		ClusterTypeID: pick.ClusterTypeID,
		Name:          "test-public-network",
		Description:   "Public network for demo",
	})
	if err != nil {
		log.Fatalf("[FATAL] %v", err)
	}
	fmt.Printf("Public network created: ID=%s, %s/%d, gateway %s, type %s\n",
		network.ID, network.NetworkPrefix, network.PrefixLength, network.Gateway, network.NetworkType)

	fmt.Println("\n=== Getting public network details ===")
	network, err = client.GetPublicNetwork(ctx, network.ID)
	if err != nil {
		log.Fatalf("Failed to get public network: %v", err)
	}
	fmt.Printf("Public network %s (%s), state %s\n", network.Name, network.ID, network.State)

	fmt.Println("\n=== Tagging the public network ===")
	if err := client.AddPublicNetworkTag(ctx, network.ID, &sdk.AddNetworkTagRequest{Tag: "demo"}); err != nil {
		log.Fatalf("Failed to add tag: %v", err)
	}
	if err := client.DeletePublicNetworkTag(ctx, network.ID, "demo"); err != nil {
		log.Fatalf("Failed to delete tag: %v", err)
	}
	fmt.Println("Tag 'demo' added and removed")

	fmt.Println("\n=== Listing public networks ===")
	networks, err := client.GetPublicNetworkList(ctx)
	if err != nil {
		log.Fatalf("Failed to list public networks: %v", err)
	}
	fmt.Printf("Found %d public networks\n", len(networks))

	fmt.Println("\n=== Returning the public network to the pool ===")
	if err := client.DeletePublicNetworkAndWait(ctx, network.ID); err != nil {
		log.Fatalf("Failed to delete public network: %v", err)
	}
	fmt.Printf("Public network %s returned to the pool\n", network.ID)
}
