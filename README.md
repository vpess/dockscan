# 🐋 Dockscan

Dockscan is a CLI tool built in Go and designed to perform security scans on container images. It integrates with Trivy for vulnerability analysis and OWASP ZAP for web application security testing. The tool can be used in both interactive mode (with a menu) and CLI mode (with flags) to provide flexibility in how users choose to run their scans.

Dockscan uses Docker to run the scans in isolated environments, ensuring that the host system remains secure while analyzing container images. **Make sure Docker is running and [configured with proper permissions](https://docs.docker.com/engine/install/linux-postinstall/) to allow Dockscan to execute the necessary commands.**

## Interactive mode 
 Use the **Interactive Mode** by simply running `dockscan` without arguments to enjoy a guided experience.

<img src="readme-assets/menu.gif" alt="Demo" width="783" height="252">

### Interactive menu shortcuts

| Key | Action |
| --- | --- |
| `↑`/`↓`, `k`/`j`, `h`/`l` | Move the cursor |
| `Enter` | Toggle the current scan or confirm the selection |
| `s` / `t` / `z` | Toggle SonarQube / Trivy / Zap |
| `2` | Select only SonarQube + Trivy and move the cursor to Confirm |
| `q` | Exit without scanning |

`q` also closes the container and compose service selection menus.

## Flag mode

When you run `dockscan --help`, you will see the following usage information:
```
🐋 Dockscan - Container Security Scanner

USAGE:
  dockscan [flags]

OPTIONS:
  -c, --container string   Image of the targeted container (e.g., 'nginx:latest')
                           Optional: uses docker-compose.yml in the current directory when omitted
  -s, --scan string        Scan type(s), comma-separated (sonar, trivy, zap, full)
  -q, --quiet              Run in quiet mode (no output)
  -h, --help               Show this help message

AVAILABLE SCANS:
  sonar      Static code analysis using SonarQube
  trivy      Vulnerability scan (Static Analysis) using Trivy
  zap        Web application security scan (DAST) using OWASP ZAP
  full       Run all available scans in parallel

EXAMPLES:
  $ dockscan -c my_container -s trivy      # CLI modeflags
  $ dockscan -c my_container -s trivy,zap  # Multiple scans
  $ dockscan -c my_container -s full       # All scans in parallel
  $ dockscan -s trivy                      # Container resolved from docker-compose.yml
  $ dockscan -s trivy                      # Dockerfile in the current directory: builds, scans, removes the image
  $ dockscan -c stopped_container -s trivy # Stopped containers are accepted
  $ dockscan -c nginx:latest -s trivy      # Image without a container
  $ dockscan -s sonar                      # No container needed if ./sonar-project.properties exists
  $ dockscan                               # Interactive mode (menu)

LEARN MORE:
  Full documentation and source code available at:
  https://github.com/vpess/dockscan

```

### Using a compose file

When `-c` is omitted in flag mode, Dockscan looks for a compose file in the
current directory (`compose.yaml`, `compose.yml`, `docker-compose.yaml`, or
`docker-compose.yml`). Only services with a non-empty `ports` entry are
considered, since Dockscan scans running containers:

- A single eligible service is used automatically.
- If the compose file declares more than one eligible service, Dockscan shows a
  menu so you can choose which one to scan.
- Services without `ports` (including script-only services) are ignored; `expose`
  alone does not make a service eligible.
- `container_name` is honored; otherwise the running container is matched by its
  `com.docker.compose.service` label.
- If no compose file is found, or no service has `ports` defined, the interactive
  container menu is shown.

`-c` always takes precedence over the compose file.

## Parallel scans

Selected scans always run concurrently (one goroutine per scan) to reduce total
execution time. `-s full` expands into its three scans.

- In non-TTY terminals, CI, or quiet mode (`-q`), the multi-line animated spinner
  falls back to serialized plain logs (quiet mode stays silent).

The parallel spinner shows one line per scan, in the style of `apt update`:

```
 ⣾ 📊 SonarQube scan running...
 ⣷ 🕋 Trivy scan running...
 ⣯ ⚡ Zap scan running at http://localhost:8080...
```

Each line switches to a final `✔`/`✖` state when the scan completes. A summary is
printed at the end. If a scan fails, the others still run to completion. Pressing
`Ctrl+C` cancels the `docker` client processes (containers started with `--rm`
may need to be removed manually).

## 🔎 SonarQube

Dockscan runs the following command to perform a quality and security code scan using SonarQube:

```docker
docker run --name dockscan-sonar-<container>-<timestamp> \
  -v "project_dir:/usr/src" \
  sonarsource/sonar-scanner-cli:latest \
  -D<key>=<value> ...  # one per property in sonar-project.properties, except sonar.token
                       # plus -Dsonar.qualitygate.wait=false, set by dockscan
```

The scanner reads `sonar.host.url` and `sonar.token` from the mounted `sonar-project.properties`. No credentials are passed as environment variables or command-line arguments, so they do not appear in `docker inspect`.

The scan has a 10-minute timeout, including the time spent waiting for the server. The container is removed when the scan ends, even on timeout or cancellation. The SonarQube CLI output is saved to `dockscan-reports/.sonar-scanner-<container>_<timestamp>.log`, and the scanner does not wait for the quality gate. Instead, Dockscan waits for the SonarQube server to finish processing the analysis by polling, then retrieves the quality gate status and issues for that analysis.

No running container is required: when `dockscan` runs in a directory containing `sonar-project.properties`, `-s sonar` scans that directory directly (the interactive menu also offers "Current directory"). The reports and log then use the directory name instead of the container name (e.g. `sonar-issues-<directory>_<timestamp>.json`). Trivy (via Dockerfile or image) does not need one either; ZAP does.

The project directory must have a file named `sonar-project.properties` with the following content:

```
#must-have arguments
sonar.host.url=host_address
sonar.token=user_token (generate at host_address/account/security)
sonar.projectKey=go to "Project Information" on the related project
sonar.projectName=project name or title
sonar.sourceEncoding=UTF-8

#recommended scan arguments
sonar.sources=src
sonar.tests=src
sonar.test.inclusions=**/*.spec.ts,**/*.test.ts

sonar.exclusions=**/node_modules/**,**/dist/**,**/*.html,**/cypress/**,**/*.spec.ts,**/*.test.ts
sonar.typescript.tsconfigPath=tsconfig.json

sonar.qualitygate.wait=true
```

More details about project setup at SonarQube can be found in its [official documentation](https://docs.sonarsource.com/sonarqube-server/latest/analyzing-source-code/scanners/sonarscanner/).

## 🛡️ Trivy

Dockscan runs the following command to perform a vulnerability scan using Trivy:

```docker
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock aquasec/trivy:latest image $container_image_name --db-repository ghcr.io/aquasecurity/trivy-db:2  --db-repository public.ecr.aws/aquasecurity/trivy-db:2  --java-db-repository public.ecr.aws/aquasecurity/trivy-java-db  --java-db-repository ghcr.io/aquasecurity/trivy-java-db --timeout 15m --scanners vuln --ignore-unfixed  --format template --template "@/contrib/html.tpl"
```

More details about Trivy can be found in its [official documentation](https://trivy.dev/docs/latest/references/configuration/cli/trivy/).

### Without a running container

Trivy only needs an image. With `-c`, the value can be a running or stopped container, or an image name (local, or pulled by Trivy). When `dockscan -s trivy` runs in a directory with a `Dockerfile` (and no `-c`), the image is built from it (log in `dockscan-reports/.docker-build-<directory>_<timestamp>.log`), scanned, and removed when the scan ends, even on failure or Ctrl+C. ZAP still requires a running container; in a `full` scan without one, ZAP is skipped.

## ⚡ OWASP ZAP

Dockscan runs the following command to perform a web application security scan using OWASP ZAP:

```docker
docker run --rm -v $(pwd):/zap/wrk/:rw --network="host" -t ghcr.io/zaproxy/zaproxy:stable zap-full-scan.py -t http://localhost:$port -r zap-report-$image_name_$datetimeStr.html
```

More details about OWASP ZAP can be found in its [official documentation](https://www.zaproxy.org/docs/desktop/start/features/).

## 📊 Reports
All security reports are automatically organized in the `./dockscan-reports` folder relative to your current directory.

## ⬇️ Download

Pre-built binaries for Linux and Windows are available in the [Releases](https://github.com/vpess/dockscan/releases) section of this repository.

## 🛠️ Installation from source

Ensure you have [Go](https://go.dev/doc/install) installed:

### 🐧 Linux
```bash
git clone https://github.com/vpess/dockscan.git
cd dockscan
make build
chmod +x bin/dockscan
sudo mv bin/dockscan /usr/local/bin/ # Optional: add to your path
```

### 🪟 Windows
>If you don't have `make` installed, you can build directly using
>
>```powershell
>go build -o bin/dockscan.exe main.go
>```

```powershell
git clone https://github.com/vpess/dockscan.git
cd dockscan
make build # If you have "make" installed
go build -o bin/dockscan.exe main.go # If you don't have "make" installed
./bin/dockscan.exe # To run it immediately
```