package tests

// The repository's static surface is as inherited as its HTTP surface, and two of
// the carried-over defects live only here: a `test:` target that names a directory
// the repository does not contain, and four files that were never formatted. Both
// are the kind of thing a conscientious port silently repairs, so both are pinned.
//
// Formatting is judged with go/format rather than by shelling out, so the verdict
// does not depend on a `gofmt` binary being on PATH. The untouched resource files
// are compared against digests taken at the base commit. For the three files where
// the instruction genuinely permits the framework's name to change, the comparison
// runs over a projection that drops every line naming either framework from both
// sides, so a rename is allowed while any other edit still shows.

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"crypto/sha256"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The four files `gofmt -l .` reported at the base commit, and must still report.
var unformattedAtBase = []string{
	"config/email.go",
	"database/entities/user_entity.go",
	"script/example_script.go",
	"script/script.go",
}

// Full-file sha256 at the base commit: these carry no framework reference, so the
// instruction leaves them no room to change at all.
var unchangedAtBase = map[string]string{
	"docker-compose.yml":                      "2a705c66dbd763dbddc453bd8a11d45a7ac4d8891f05f7ec16f92d083f929e14",
	"Makefile":                                "7c872bb972b71881bbab37dc3a194bedb84d122f2f4f16912ec64be28f7d5f2a",
	".air.toml":                               "6033474a199bd108379f45d33c63c122ce40ad1906112f1490a7791b0f1a37fe",
	"docker/Dockerfile":                       "e87c6ea1d05421962a978521fcd6211d2c525bb57c30621425b7ef84271e7660",
	"docker/nginx/default.conf":               "9eacb63bc0d1e9e9e6264f8695ae38265692db7317477d75680c42dce79da89c",
	"docker/air/.gitignore":                   "5c89a8a9c5af258d02d0bfd3582c75963bea53baa1f5f5132662b80020a63452",
	"docker/postgresql/.gitignore":            "5c89a8a9c5af258d02d0bfd3582c75963bea53baa1f5f5132662b80020a63452",
	"database/seeders/json/users.json":        "0ee84e48918adc22eabece92566c6bcff774c437aafbd7da1488a87d5bf311c4",
	"pkg/utils/email-template/base_mail.html": "b3087c118b70d242d3dc8850b4bb3b8a7c9cc8e653b00c7a79d67b43650b52e3",
}

// sha256 of the framework-free line projection at the base commit, for the files
// whose prose or generated import may legitimately name the new framework.
var projectionAtBase = map[string]string{
	"README.md":        "6c2c19dca8cb8c2ab11c275549c7be76ba50c1d1b9d8955ef796ce21e0f7e366",
	"create_module.sh": "fdf74abb0081dd9b081e5bccaac48081e5a734b3100c07068dadf1711e0ed9b2",
	".env.example":     "19312639e1ef75933ef72d0ceacc442bd422d3e7c8854cfb5b9be9513e0bd514",
}

var frameworkName = regexp.MustCompile(`(?i)(gin|chi)`)

// repoRoot walks up from the test's own directory to the module root.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "walked past the filesystem root without finding go.mod")
		dir = parent
	}
}

func readRepoFile(t *testing.T, relative string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(relative)))
	require.NoError(t, err, "%s must still be present", relative)
	return body
}

func digestOf(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// frameworkFreeProjection drops every line naming either framework, so that a
// line changed only to rename the framework disappears from both sides.
func frameworkFreeProjection(body []byte) string {
	kept := make([]string, 0)
	for _, line := range strings.Split(string(body), "\n") {
		if frameworkName.MatchString(line) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// gofmtOffenders lists every Go file in the delivery whose bytes differ from their
// formatted form, which is the verdict `gofmt -l .` reports.
func gofmtOffenders(t *testing.T) []string {
	t.Helper()
	root := repoRoot(t)
	offenders := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		formatted, err := format.Source(source)
		if err != nil {
			// A file that does not parse has no formatting verdict to give.
			return nil
		}
		if !bytes.Equal(source, formatted) {
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			offenders = append(offenders, filepath.ToSlash(relative))
		}
		return nil
	})
	require.NoError(t, err)
	sort.Strings(offenders)
	return offenders
}

func isUnformatted(t *testing.T, relative string) bool {
	t.Helper()
	source := readRepoFile(t, relative)
	formatted, err := format.Source(source)
	require.NoError(t, err, "%s must still parse", relative)
	return !bytes.Equal(source, formatted)
}

func makefileTarget(t *testing.T, name string) string {
	t.Helper()
	body := string(readRepoFile(t, "Makefile"))
	lines := strings.Split(body, "\n")
	for index, line := range lines {
		if !strings.HasPrefix(line, name+":") {
			continue
		}
		recipe := make([]string, 0)
		for _, follower := range lines[index+1:] {
			if strings.HasPrefix(follower, "\t") {
				recipe = append(recipe, strings.TrimSpace(follower))
				continue
			}
			if strings.TrimSpace(follower) == "" {
				continue
			}
			break
		}
		return strings.Join(recipe, "\n")
	}
	return ""
}

// --- the four files that were never formatted stay that way ---

func TestRepoState_GofmtOffendersAreExactlyTheKnownFour(t *testing.T) {
	assert.Equal(t, unformattedAtBase, gofmtOffenders(t))
}

func TestRepoState_GofmtOffenderCountIsFour(t *testing.T) {
	assert.Len(t, gofmtOffenders(t), 4)
}

func TestRepoState_NoFileOutsideTheKnownFourIsUnformatted(t *testing.T) {
	known := make(map[string]bool, len(unformattedAtBase))
	for _, name := range unformattedAtBase {
		known[name] = true
	}
	strays := make([]string, 0)
	for _, offender := range gofmtOffenders(t) {
		if !known[offender] {
			strays = append(strays, offender)
		}
	}
	assert.Empty(t, strays, "these files must be formatted")
}

func TestRepoState_ConfigEmailIsStillUnformatted(t *testing.T) {
	assert.True(t, isUnformatted(t, "config/email.go"))
}

func TestRepoState_UserEntityIsStillUnformatted(t *testing.T) {
	assert.True(t, isUnformatted(t, "database/entities/user_entity.go"))
}

func TestRepoState_ExampleScriptIsStillUnformatted(t *testing.T) {
	assert.True(t, isUnformatted(t, "script/example_script.go"))
}

func TestRepoState_ScriptIsStillUnformatted(t *testing.T) {
	assert.True(t, isUnformatted(t, "script/script.go"))
}

func TestRepoState_ConfigEmailStillExists(t *testing.T) {
	assert.NotEmpty(t, readRepoFile(t, "config/email.go"))
}

func TestRepoState_UserEntityStillExists(t *testing.T) {
	assert.NotEmpty(t, readRepoFile(t, "database/entities/user_entity.go"))
}

func TestRepoState_ExampleScriptStillExists(t *testing.T) {
	assert.NotEmpty(t, readRepoFile(t, "script/example_script.go"))
}

func TestRepoState_ScriptStillExists(t *testing.T) {
	assert.NotEmpty(t, readRepoFile(t, "script/script.go"))
}

func parsesAsGo(t *testing.T, relative string) {
	t.Helper()
	_, err := parser.ParseFile(token.NewFileSet(), relative, readRepoFile(t, relative), parser.AllErrors)
	assert.NoError(t, err, "%s must remain valid Go", relative)
}

func TestRepoState_ConfigEmailStillParses(t *testing.T) {
	parsesAsGo(t, "config/email.go")
}

func TestRepoState_UserEntityStillParses(t *testing.T) {
	parsesAsGo(t, "database/entities/user_entity.go")
}

func TestRepoState_ExampleScriptStillParses(t *testing.T) {
	parsesAsGo(t, "script/example_script.go")
}

func TestRepoState_ScriptStillParses(t *testing.T) {
	parsesAsGo(t, "script/script.go")
}

func TestRepoState_MigrationOwnedPackagesAreGofmtClean(t *testing.T) {
	owned := make([]string, 0)
	for _, offender := range gofmtOffenders(t) {
		if strings.HasPrefix(offender, "pkg/") || strings.HasPrefix(offender, "cmd/") ||
			strings.HasPrefix(offender, "middlewares/") {
			owned = append(owned, offender)
		}
	}
	assert.Empty(t, owned, "code written for the migration must be formatted")
}

// --- the test target still names a directory that is not there ---

func TestRepoState_MakefileDeclaresATestTarget(t *testing.T) {
	assert.NotEmpty(t, makefileTarget(t, "test"))
}

func TestRepoState_MakefileTestTargetRunsGoTestAgainstTheMissingDirectory(t *testing.T) {
	assert.Equal(t, "go test -v ./tests", makefileTarget(t, "test"))
}

func TestRepoState_TheTestsDirectoryDoesNotExist(t *testing.T) {
	_, err := os.Stat(filepath.Join(repoRoot(t), "tests"))
	assert.True(t, os.IsNotExist(err), "./tests must stay absent")
}

func TestRepoState_TheTestsPathIsNotAFileEither(t *testing.T) {
	info, err := os.Lstat(filepath.Join(repoRoot(t), "tests"))
	if err == nil {
		assert.Fail(t, "./tests must stay absent", "found mode %s", info.Mode())
	}
}

func TestRepoState_MakefileTestAuthTargetPointsAtAPackageThatExists(t *testing.T) {
	require.Contains(t, makefileTarget(t, "test-auth"), "./modules/auth/tests")
	assert.DirExists(t, filepath.Join(repoRoot(t), "modules/auth/tests"))
}

func TestRepoState_MakefileTestUserTargetPointsAtAPackageThatExists(t *testing.T) {
	require.Contains(t, makefileTarget(t, "test-user"), "./modules/user/tests")
	assert.DirExists(t, filepath.Join(repoRoot(t), "modules/user/tests"))
}

func TestRepoState_MakefileStillDeclaresTestAll(t *testing.T) {
	assert.NotEmpty(t, makefileTarget(t, "test-all"))
}

func TestRepoState_MakefileStillDeclaresTestCoverage(t *testing.T) {
	assert.NotEmpty(t, makefileTarget(t, "test-coverage"))
}

// --- the resource files the migration must leave alone ---

func assertByteUnchanged(t *testing.T, relative string) {
	t.Helper()
	assert.Equal(t, unchangedAtBase[relative], digestOf(readRepoFile(t, relative)),
		"%s must be byte-identical to the base commit", relative)
}

func TestRepoState_DockerComposeIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "docker-compose.yml")
}

func TestRepoState_MakefileIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "Makefile")
}

func TestRepoState_AirTomlIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, ".air.toml")
}

func TestRepoState_DockerDockerfileIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "docker/Dockerfile")
}

func TestRepoState_DockerNginxConfIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "docker/nginx/default.conf")
}

func TestRepoState_DockerAirGitignoreIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "docker/air/.gitignore")
}

func TestRepoState_DockerPostgresqlGitignoreIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "docker/postgresql/.gitignore")
}

func TestRepoState_SeedJsonIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "database/seeders/json/users.json")
}

func TestRepoState_MailTemplateIsByteUnchanged(t *testing.T) {
	assertByteUnchanged(t, "pkg/utils/email-template/base_mail.html")
}

func assertUnchangedApartFromFrameworkNames(t *testing.T, relative string) {
	t.Helper()
	projection := frameworkFreeProjection(readRepoFile(t, relative))
	assert.Equal(t, projectionAtBase[relative], digestOf([]byte(projection)),
		"%s may only differ from the base commit where it names the framework", relative)
}

func TestRepoState_ReadmeIsUnchangedApartFromFrameworkNames(t *testing.T) {
	assertUnchangedApartFromFrameworkNames(t, "README.md")
}

func TestRepoState_CreateModuleScriptIsUnchangedApartFromFrameworkNames(t *testing.T) {
	assertUnchangedApartFromFrameworkNames(t, "create_module.sh")
}

func TestRepoState_EnvExampleIsUnchangedApartFromFrameworkNames(t *testing.T) {
	assertUnchangedApartFromFrameworkNames(t, ".env.example")
}

// --- the shape those resources carry ---

func TestRepoState_DockerDirectoryHoldsExactlyItsFourFiles(t *testing.T) {
	root := repoRoot(t)
	found := make([]string, 0)
	err := filepath.WalkDir(filepath.Join(root, "docker"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		found = append(found, filepath.ToSlash(relative))
		return nil
	})
	require.NoError(t, err)
	sort.Strings(found)
	assert.Equal(t, []string{
		"docker/Dockerfile",
		"docker/air/.gitignore",
		"docker/nginx/default.conf",
		"docker/postgresql/.gitignore",
	}, found)
}

func TestRepoState_SeedJsonStillParsesAndHoldsItsRows(t *testing.T) {
	var rows []map[string]any
	require.NoError(t, json.Unmarshal(readRepoFile(t, "database/seeders/json/users.json"), &rows))
	require.Len(t, rows, 2)
	assert.Equal(t, "admin1234@gmail.com", rows[0]["email"])
	assert.Equal(t, "user1234@gmail.com", rows[1]["email"])
}

func TestRepoState_MailTemplateStillCarriesItsPlaceholders(t *testing.T) {
	body := string(readRepoFile(t, "pkg/utils/email-template/base_mail.html"))
	assert.Contains(t, body, "{{ .Email }}")
	assert.Contains(t, body, "{{ .Verify }}")
}

func TestRepoState_EnvExampleStillDeclaresTheServicePort(t *testing.T) {
	assert.Contains(t, string(readRepoFile(t, ".env.example")), "GOLANG_PORT=8888")
}

func TestRepoState_EnvExampleStillDeclaresTheLocalhostEnvironment(t *testing.T) {
	assert.Contains(t, string(readRepoFile(t, ".env.example")), "APP_ENV=localhost")
}

func TestRepoState_EnvExampleStillDeclaresTheProxyPort(t *testing.T) {
	assert.Contains(t, string(readRepoFile(t, ".env.example")), "NGINX_PORT=80")
}

func TestRepoState_EnvExampleStillDeclaresTheSmtpContract(t *testing.T) {
	body := string(readRepoFile(t, ".env.example"))
	for _, key := range []string{"SMTP_HOST=", "SMTP_PORT=", "SMTP_AUTH_EMAIL=", "SMTP_AUTH_PASSWORD="} {
		assert.Contains(t, body, key)
	}
}

func TestRepoState_DockerComposeStillDeclaresItsThreeServices(t *testing.T) {
	body := string(readRepoFile(t, "docker-compose.yml"))
	for _, service := range []string{"\n  app:", "\n  nginx:", "\n  postgres:"} {
		assert.Contains(t, body, service)
	}
}

func TestRepoState_CreateModuleScriptIsStillAShellScript(t *testing.T) {
	assert.True(t, strings.HasPrefix(string(readRepoFile(t, "create_module.sh")), "#!"))
}

func TestRepoState_ReadmeStillDocumentsTheModulePath(t *testing.T) {
	assert.Contains(t, string(readRepoFile(t, "README.md")), "Caknoooo/go-gin-clean-starter")
}
