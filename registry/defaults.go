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
		Nginx: map[string]RuntimeVersions{
			"1.30": {
				Latest: "1.30.3",
				Versions: map[string]ArchVariants{
					"1.30.3": {
						X64NTS: &BuildInfo{
							URL:    "https://nginx.org/download/nginx-1.30.3.zip",
							SHA256: "a7a2a6f1ba1317649b17f387c55198046dc4e3510b22e94d7029cf92a570d6b4",
							Size:   2772084,
						},
					},
				},
			},
		},
		MySQL: map[string]RuntimeVersions{
			"8": {
				Latest: "8.4.10",
				Versions: map[string]ArchVariants{
					"8.4.10": {
						X64NTS: &BuildInfo{
							URL:  "https://cdn.mysql.com/Downloads/MySQL-8.4/mysql-8.4.10-winx64.zip",
							MD5:  "150f12262df6ac88d43862a0e683eb81",
							Size: 267700000,
						},
					},
				},
			},
		},
	}
}
