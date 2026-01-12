package platform

import (
	"runtime"
	"testing"
)

func TestDetect(t *testing.T) {
	p := Detect()
	
	// Should return a valid platform
	if p == Unknown {
		t.Error("Platform detection returned Unknown")
	}
	
	// Should match the runtime OS
	switch runtime.GOOS {
	case "linux":
		if p != Linux {
			t.Errorf("Expected Linux platform, got %v", p)
		}
	case "darwin":
		if p != MacOS {
			t.Errorf("Expected MacOS platform, got %v", p)
		}
	case "windows":
		if p != Windows && p != MSYS2 {
			t.Errorf("Expected Windows or MSYS2 platform, got %v", p)
		}
	}
}

func TestPlatformString(t *testing.T) {
	tests := []struct {
		platform Platform
		expected string
	}{
		{Linux, "Linux"},
		{MacOS, "macOS"},
		{Windows, "Windows"},
		{MSYS2, "MSYS2"},
		{Unknown, "Unknown"},
	}
	
	for _, tt := range tests {
		result := tt.platform.String()
		if result != tt.expected {
			t.Errorf("Platform.String() for %v = %v, want %v", tt.platform, result, tt.expected)
		}
	}
}

func TestGetPlatformInfo(t *testing.T) {
	info := GetPlatformInfo()
	
	// Should contain OS and architecture
	if info == "" {
		t.Error("GetPlatformInfo() returned empty string")
	}
	
	// Should contain the runtime GOOS
	if !containsSubstring(info, runtime.GOOS) {
		t.Errorf("GetPlatformInfo() should contain %s, got %s", runtime.GOOS, info)
	}
	
	// Should contain the runtime GOARCH
	if !containsSubstring(info, runtime.GOARCH) {
		t.Errorf("GetPlatformInfo() should contain %s, got %s", runtime.GOARCH, info)
	}
}

func TestIsWindows(t *testing.T) {
	result := IsWindows()
	expected := (runtime.GOOS == "windows")
	
	if result != expected {
		t.Errorf("IsWindows() = %v, want %v", result, expected)
	}
}

func TestIsUnix(t *testing.T) {
	result := IsUnix()
	
	// Unix-like includes Linux, macOS, and MSYS2
	isUnixLike := (runtime.GOOS == "linux" || runtime.GOOS == "darwin" || runtime.GOOS == "windows")
	
	if result != isUnixLike {
		t.Errorf("IsUnix() = %v, want %v", result, isUnixLike)
	}
}

func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
