package oceanus

import (
	"context"
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	regionv20220627 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/region/v20220627"
)

// TestDescribeOceanusRegionIdFallbackOnQueryError verifies that the built-in
// fallback id resolves ap-shanghai-adc when DescribeRegions fails.
func TestDescribeOceanusRegionIdFallbackOnQueryError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusRegions",
		func(_ context.Context) ([]*regionv20220627.RegionInfo, error) {
			return nil, fmt.Errorf("region api unavailable")
		})

	id, err := (&OceanusService{}).DescribeOceanusRegionId(context.Background(), "ap-shanghai-adc")
	if err != nil {
		t.Fatalf("DescribeOceanusRegionId failed: %v", err)
	}
	if id != 78 {
		t.Errorf("region id = %d, want 78", id)
	}
}

// TestDescribeOceanusRegionIdFallbackWhenNotListed verifies that the built-in
// fallback id resolves ap-shanghai-adc when DescribeRegions succeeds but does
// not list the region.
func TestDescribeOceanusRegionIdFallbackWhenNotListed(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusRegions",
		func(_ context.Context) ([]*regionv20220627.RegionInfo, error) {
			return []*regionv20220627.RegionInfo{
				{Region: strOrNil(true, "ap-guangzhou"), RegionIdMC: strOrNil(true, "1")},
			}, nil
		})

	id, err := (&OceanusService{}).DescribeOceanusRegionId(context.Background(), "ap-shanghai-adc")
	if err != nil {
		t.Fatalf("DescribeOceanusRegionId failed: %v", err)
	}
	if id != 78 {
		t.Errorf("region id = %d, want 78", id)
	}
}

// TestDescribeOceanusRegionIdPrefersDynamicResult verifies that the dynamic
// lookup wins when DescribeRegions resolves the region.
func TestDescribeOceanusRegionIdPrefersDynamicResult(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusRegions",
		func(_ context.Context) ([]*regionv20220627.RegionInfo, error) {
			return []*regionv20220627.RegionInfo{
				{Region: strOrNil(true, "ap-guangzhou"), RegionIdMC: strOrNil(true, "1")},
			}, nil
		})

	id, err := (&OceanusService{}).DescribeOceanusRegionId(context.Background(), "ap-guangzhou")
	if err != nil {
		t.Fatalf("DescribeOceanusRegionId failed: %v", err)
	}
	if id != 1 {
		t.Errorf("region id = %d, want 1", id)
	}
}

// TestDescribeOceanusRegionIdErrorWithoutFallback verifies that an unknown
// region still fails when the fallback table has no entry for it.
func TestDescribeOceanusRegionIdErrorWithoutFallback(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusRegions",
		func(_ context.Context) ([]*regionv20220627.RegionInfo, error) {
			return nil, fmt.Errorf("region api unavailable")
		})

	if _, err := (&OceanusService{}).DescribeOceanusRegionId(context.Background(), "ap-unknown"); err == nil {
		t.Fatal("DescribeOceanusRegionId should fail for an unknown region")
	}
}

// TestDescribeOceanusZoneIdFallbackOnQueryError verifies that the built-in
// fallback ids resolve the ap-shanghai-adc zones when DescribeZones fails.
func TestDescribeOceanusZoneIdFallbackOnQueryError(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusZones",
		func(_ context.Context) ([]*regionv20220627.ZoneInfo, error) {
			return nil, fmt.Errorf("zone api unavailable")
		})

	cases := map[string]int64{
		"ap-shanghai-adc-1": 780001,
		"ap-shanghai-adc-4": 780004,
	}

	for zone, want := range cases {
		got, err := (&OceanusService{}).DescribeOceanusZoneId(context.Background(), zone)
		if err != nil {
			t.Fatalf("DescribeOceanusZoneId(%s) failed: %v", zone, err)
		}
		if got != want {
			t.Errorf("zone %s id = %d, want %d", zone, got, want)
		}
	}
}

// TestDescribeOceanusZoneIdPrefersDynamicResult verifies that the dynamic
// lookup wins when DescribeZones resolves the zone.
func TestDescribeOceanusZoneIdPrefersDynamicResult(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusZones",
		func(_ context.Context) ([]*regionv20220627.ZoneInfo, error) {
			return []*regionv20220627.ZoneInfo{
				{Zone: strOrNil(true, "ap-guangzhou-1"), ZoneId: strOrNil(true, "100001")},
			}, nil
		})

	id, err := (&OceanusService{}).DescribeOceanusZoneId(context.Background(), "ap-guangzhou-1")
	if err != nil {
		t.Fatalf("DescribeOceanusZoneId failed: %v", err)
	}
	if id != 100001 {
		t.Errorf("zone id = %d, want 100001", id)
	}
}

// TestDescribeOceanusZoneIdErrorWithoutFallback verifies that an unknown zone
// still fails when the fallback table has no entry for it.
func TestDescribeOceanusZoneIdErrorWithoutFallback(t *testing.T) {
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyMethodFunc(&OceanusService{}, "DescribeOceanusZones",
		func(_ context.Context) ([]*regionv20220627.ZoneInfo, error) {
			return nil, fmt.Errorf("zone api unavailable")
		})

	if _, err := (&OceanusService{}).DescribeOceanusZoneId(context.Background(), "ap-unknown-1"); err == nil {
		t.Fatal("DescribeOceanusZoneId should fail for an unknown zone")
	}
}
