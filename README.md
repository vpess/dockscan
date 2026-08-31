# 🐋 Dockscan

Dockscan is a CLI tool built in Go and designed to perform security scans on container images. It integrates with Trivy for vulnerability analysis and OWASP ZAP for web application security testing. The tool can be used in both interactive mode (with a menu) and CLI mode (with flags) to provide flexibility in how users choose to run their scans.

Dockscan uses Docker to run the scans in isolated environments, ensuring that the host system remains secure while analyzing container images. **Make sure Docker is running and [configured with proper permissions](https://docs.docker.com/engine/install/linux-postinstall/) to allow Dockscan to execute the necessary commands.**

## Interactive mode 
 Use the **Interactive Mode** by simply running `dockscan` without arguments to enjoy a guided experience.

<img src="readme-assets/menu.gif" alt="Demo" width="783" height="252">

## Flag mode

When you run `dockscan --help`, you will see the following usage information:
```
🐋 Dockscan - Container Security Scanner

USAGE:
  dockscan [flags]

OPTIONS:
  -c, --container string   Image of the targeted container (e.g., 'nginx:latest')
  -s, --scan string        Scan type(s), comma-separated (sonar, trivy, zap, full)
  -q, --quiet              Run in quiet mode (no output)
  -h, --help               Show this help message

AVAILABLE SCANS:
  trivy      Vulnerability scan (Static Analysis) using Trivy
  zap        Web application security scan (DAST) using OWASP ZAP
  full       Run all available scans sequentially

EXAMPLES:
  $ dockscan -c my_container -s trivy    # CLI modeflags
  $ dockscan -c my_container -s trivy,zap  # Multiple scans
  $ dockscan                             # Interactive mode (menu)

LEARN MORE:
  Full documentation and source code available at:
  https://github.com/vpess/dockscan

```

## 🔎 SonarQube

Dockscan runs the following command to perform a quality and security code scan using SonarQube:

```docker
docker run --rm \
  -e SONAR_HOST_URL="host_address" \
  -e SONAR_TOKEN="user_token" \
  -v "project_dir:/usr/src" \
  sonarsource/sonar-scanner-cli:latest \
  #other scan arguments are passed through sonar-project.properties.
```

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