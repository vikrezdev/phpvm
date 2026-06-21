package registry

import "time"

func Default() *Registry {
	return &Registry{
		Schema:    1,
		UpdatedAt: time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC),
		PHP: map[string]RuntimeVersions{
			"8.4": {
				Latest: "8.4.22",
				Versions: map[string]ArchVariants{
					"8.4.22": {
						X64NTS: &BuildInfo{
							URL:    "https://downloads.php.net/~windows/releases/php-8.4.22-nts-Win32-vs17-x64.zip",
							SHA256: "f661da9a4a6b7992a8e801ec7441ee22a2b5a6cd0ff178559a81427c9803f45a",
							Size:   33200000,
						},
					},
				},
			},
			"8.3": {
				Latest: "8.3.31",
				Versions: map[string]ArchVariants{
					"8.3.31": {
						X64NTS: &BuildInfo{
							URL:    "https://downloads.php.net/~windows/releases/php-8.3.31-nts-Win32-vs16-x64.zip",
							SHA256: "389c1327d325f6b6b3b892a5b2e1484ca5b5df775b6c4ddf5d1b5dc3b34ac761",
							Size:   32200000,
						},
					},
				},
			},
		},
	}
}
