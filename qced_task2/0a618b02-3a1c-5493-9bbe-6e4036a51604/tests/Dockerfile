# Verifier image for man-harmonica (Harbor 0.24 separate verifier). Harbor builds it from tests/ because task.toml
# sets no [verifier.environment].docker_image; the image bundles tests/ at /tests.
# The source and m2 stages repeat environment/Dockerfile, so grading uses the same JDK 21, Maven 3.9.9 and offline
# Maven repository the agent had (at /opt/m2, readable by the unprivileged user delivered code runs as). Grading needs
# no Go: the original's results are recorded in config.json. Keep the stages in sync with environment/Dockerfile.
# The agent never runs here: Harbor uploads the agent's /workspace after the agent finishes ([[artifacts]]).

FROM golang:1.23.12@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS source
ARG REPO=https://github.com/charmbracelet/harmonica.git
ARG COMMIT=0ff76e405449b47bd60f1df4820d880081692d3c
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

FROM maven:3.9.9-eclipse-temurin-21@sha256:3a4ab3276a087bf276f79cae96b1af04f53731bec53fb2e651aca79e4b10211e AS m2
RUN set -eux; \
    mkdir -p /seed/src/main/java/seed /seed/src/test/java/seed; \
    printf '%s\n' 'package seed;' 'public final class Seed { public static int one() { return 1; } }' \
        > /seed/src/main/java/seed/Seed.java; \
    printf '%s\n' 'package seed;' 'import org.junit.jupiter.api.Test;' 'import org.junit.jupiter.params.ParameterizedTest;' \
        'import org.junit.jupiter.params.provider.ValueSource;' 'import static org.junit.jupiter.api.Assertions.assertEquals;' \
        'class SeedTest { @Test void one() { assertEquals(1, Seed.one()); }' \
        '  @ParameterizedTest @ValueSource(ints = {1}) void p(int v) { assertEquals(v, Seed.one()); } }' \
        > /seed/src/test/java/seed/SeedTest.java; \
    printf '%s\n' '<project xmlns="http://maven.apache.org/POM/4.0.0"><modelVersion>4.0.0</modelVersion>' \
        '<groupId>seed</groupId><artifactId>seed</artifactId><version>1</version>' \
        '<properties><maven.compiler.release>17</maven.compiler.release><project.build.sourceEncoding>UTF-8</project.build.sourceEncoding></properties>' \
        '<dependencies><dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><version>5.10.1</version><scope>test</scope></dependency></dependencies>' \
        '<build><plugins>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-compiler-plugin</artifactId><version>3.13.0</version></plugin>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-surefire-plugin</artifactId><version>3.2.5</version></plugin>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-jar-plugin</artifactId><version>3.4.1</version></plugin>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-checkstyle-plugin</artifactId><version>3.3.1</version></plugin>' \
        '</plugins></build></project>' > /seed/pom.xml; \
    cd /seed; \
    mvn -B -q -Dmaven.repo.local=/opt/m2 clean install checkstyle:check -Dcheckstyle.failOnViolation=false; \
    mvn -B -q -Dmaven.repo.local=/opt/m2 checkstyle:check -Dcheckstyle.config.location=google_checks.xml -Dcheckstyle.failOnViolation=false; \
    mvn -B -q -o -Dmaven.repo.local=/opt/m2 clean verify; \
    rm -rf /opt/m2/seed

FROM maven:3.9.9-eclipse-temurin-21@sha256:3a4ab3276a087bf276f79cae96b1af04f53731bec53fb2e651aca79e4b10211e
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 TERM=xterm-256color
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux; \
    rm -rf /var/lib/apt/lists/*
COPY --from=m2 /opt/m2/ /opt/m2/
# The JUnit Platform console launcher (Jupiter engine and params included) that runs the hidden checks and the
# delivered suite, checked against its published sha256.
RUN set -eux; \
    mkdir -p /opt/junit; \
    curl -fsSL -o /opt/junit/junit-platform-console-standalone-1.10.1.jar \
        https://repo1.maven.org/maven2/org/junit/platform/junit-platform-console-standalone/1.10.1/junit-platform-console-standalone-1.10.1.jar; \
    echo 'b42eaa53d13576d17db5fb8b280722a6ae9e36daf95f4262bc6e96d4cb20725f  /opt/junit/junit-platform-console-standalone-1.10.1.jar' | sha256sum -c -; \
    chmod -R a+rX /opt/junit /opt/m2
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time, on the image's
# Python 3.12. Its whole dependency closure is pinned with == and fixed by sha256 (Python 3.12, manylinux x86_64 and
# aarch64): `uv pip install --require-hashes -r /opt/rewardkit-lock.txt` downloads and verifies every distribution
# into the uv cache, and the offline uvx run below (the same command test.sh runs) proves grading resolves from
# those verified files alone.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    printf '%s\n' \
        'aiohappyeyeballs==2.7.1 --hash=sha256:9243213661e29250eb41368e5daa826fc017156c3b8a11440826b2e3ed376472' \
        'aiohttp==3.14.5 --hash=sha256:abfda5cb094a829f7bc25216a32f7db2e85cc65bd59910f8e7b40b3d9b224764 --hash=sha256:20f085697d7e911f1f73c43ed03fafbed1e7121797e2eb5428efa80398060584 --hash=sha256:efc21a454892828368b11c2c780de0ff8bc991f73f6b99c6b66e56205470929b' \
        'aiosignal==1.4.0 --hash=sha256:053243f8b92b990551949e63930a839ff0cf0b0ebbe0597b0f3fb19e1a0fe82e' \
        'annotated-types==0.8.0 --hash=sha256:f072f4d804ea359e4eaf198b1af7a8b0943881a87f31bb764f8bf219bb9419e0' \
        'anyio==4.15.1 --hash=sha256:6152fdbbf9a77fdec97731721bebf7c4c44f7c29b424b0065826173efc7ed101' \
        'attrs==26.1.0 --hash=sha256:c647aa4a12dfbad9333ca4e71fe62ddc36f4e63b2d260a37a8b83d2f043ac309' \
        'boto3==1.43.115 --hash=sha256:6667a0c21d48dc125dbba88444bc8a601ce881a99341a0e6169f9333898e620d' \
        'botocore==1.43.115 --hash=sha256:9ceda640c868bc15f5399129e8cfdef8cbb4b350e8a99547c9b5f477cfb9619a' \
        'certifi==2026.10.19 --hash=sha256:42d35340cc5b9ba78e818ddbff0c5b1c2b779de448a340fd1b989f5fa8670e1b' \
        'charset-normalizer==3.5.2 --hash=sha256:b91363207bd9dc966a691e959bb47f64b30f7ac4b072be9968b366982f7db77c --hash=sha256:3d31298449090ab8d47b7b1b2a555ff73cac7ed438a08b7ac160980c7ebed649 --hash=sha256:1c50fe28bbc2ced33386f298650d91218076c05420e6cbd790b913adc41659e7 --hash=sha256:d19fbd981a488e22cd04883659ca6b08f50b5974f9fd7c95655ef6a043e5893f --hash=sha256:b6b751274acb69d77b3323d6b7dbaa3c7fdfc1eb829b7eb61d262f32e1af9685' \
        'click==8.5.0 --hash=sha256:255bc9599cf7748b4b1a446ccc735421bd08a2ae529a8b88597d3de5664ee360' \
        'distro==1.9.0 --hash=sha256:7bffd925d65168f85027d8da9af6bddab658135b840670a223589bc0c8ef02b2' \
        'fastuuid==0.14.0 --hash=sha256:0c9ec605ace243b6dbe3bd27ebdd5d33b00d8d1d3f580b39fdd15cd96fd71796 --hash=sha256:808527f2407f58a76c916d6aa15d58692a4a019fdf8d4c32ac7ff303b7d7af09' \
        'filelock==3.32.7 --hash=sha256:65ff0d0190ea42038b32bda4b77834fb05be2cad4c5b9b01aa4dfb3614536e52' \
        'frozenlist==1.8.0 --hash=sha256:494a5952b1c597ba44e0e78113a7266e656b9794eec897b19ead706bd7074383 --hash=sha256:96f423a119f4777a4a056b66ce11527366a8bb92f54e541ade21f2374433f6d4 --hash=sha256:0c18a16eab41e82c295618a77502e17b195883241c563b00f0aa5106fc4eaa0d' \
        'fsspec==2026.9.0 --hash=sha256:8dd6e646e99ea382bd85f97a45e6b526a442d79423a7dc673f1e2756d05fcb5f' \
        'h11==0.16.0 --hash=sha256:63cf8bbe7522de3bf65932fda1d9c2772064ffb3dae62d55932da54b31cb6c86' \
        'h2==4.4.1 --hash=sha256:0e25f1462b23c9cb82d9eb02e28bc706dac2a68cb457c6a0d74d63c8a2a5d0e6' \
        'harbor-rewardkit==0.2.3 --hash=sha256:f42f115961769cdb835db395751fa9bf7c7ad3b5088200d245e0e8c6954dc25f' \
        'hf-xet==1.7.0 --hash=sha256:2814a6e999d13464c4d679b788cc5d784eb5a4edfc638a31f10e9a11ab531ef8 --hash=sha256:fcfd6c22418e57dd5b3aea649e813b2e2cfb2aebf317b210d90f1fe4b3018b52' \
        'hpack==4.2.0 --hash=sha256:858ac0b02280fa582b5080d68db0899c62a80375e0e5413a74970c5e518b6986' \
        'httpcore==1.0.9 --hash=sha256:2d400746a40668fc9dec9810239072b40b4484b640a8c38fd654a024c7a1bf55' \
        'httpx==0.28.1 --hash=sha256:d909fcccc110f8c7faf814ca82a9a4d816bc5a6dbfea25d6591d6985b8ba59ad' \
        'huggingface-hub==1.33.0 --hash=sha256:04e434b06e100eddbce9a6e817d72693a7884b10a79bd67ab48080d5c07eb899' \
        'hyperframe==6.1.0 --hash=sha256:b03380493a519fce58ea5af42e4a42317bf9bd425596f7a0835ffce80f1a42e5' \
        'idna==3.20 --hash=sha256:ab7ae7122974553370f0bdb919e1a960b2cd1bc1ef0276416d896db81c14582c' \
        'importlib-metadata==8.9.0 --hash=sha256:e0f761b6ea91ced3b0844c14c9d955224d538105921f8e6754c00f6ca79fba7f' \
        'jinja2==3.1.6 --hash=sha256:85ece4451f492d0c13c5dd7c13a64681a86afae63a5f347908daf103ce6d2f67' \
        'jiter==0.17.0 --hash=sha256:76eb4a5c20e86f9f848286f167024890f2862258a965d254774deb7fc1545ca1 --hash=sha256:8c21265b251d99bbb40080d178a8953e35601d3a1564e05c4de4c0d2ca616797' \
        'jmespath==1.1.0 --hash=sha256:a5663118de4908c91729bea0acadca56526eb2698e83de10cd116ae0f4e97c64' \
        'jsonschema==4.26.0 --hash=sha256:d489f15263b8d200f8387e64b4c3a75f06629559fb73deb8fdfb525f2dab50ce' \
        'jsonschema-specifications==2025.9.1 --hash=sha256:98802fee3a11ee76ecaca44429fda8a41bff98b00a0f2838151b113f210cc6fe' \
        'litellm==1.106.0 --hash=sha256:f1c5de99aa3c8ce6fa5b0b940a701b219714db47ce406b194fe530712eb7b9aa --hash=sha256:eeb604f06c27ab5373e2e05e4c1f14980fd87de3a09bd9a9dc2ddab7069bd34e' \
        'markupsafe==3.0.4 --hash=sha256:6a45c3d514f2436064db00d7fc8778d888f0236ebfed649b53d13a59e69ad51b --hash=sha256:8e124f974786f831d6043728e38296969d3579db8896fe004682f5758e613581' \
        'multidict==7.1.0 --hash=sha256:0e79ed92b1dece6bb57e9b46effd74d7a5d3d00187c85466d880ed184239a698 --hash=sha256:fed6b7705d49dd07e5e0dd5f5c873fc44047e92d714299b13245b5fecac49d01 --hash=sha256:d9ef29cfd98e17085b4f91bba8fa1570bec6787d5c52ce653ed33a58785585d0' \
        'openai==2.54.0 --hash=sha256:89089789197ccdb87f173a03145ed1598d00795220c93e96cf712b1cbf5e5f2b' \
        'packaging==26.3 --hash=sha256:d7193f7c8e4e93f444fde0262bf90af30e16fa0ad0ad44cb553c87339b23cd1c' \
        'propcache==0.5.4 --hash=sha256:60a64cbccaa11b7760ce705a14ada17ba459e7ca9f23ba587eb013821032d7ef --hash=sha256:2814ecd8e818f487bee4b0f921bc4d1c176cc5fc71ac0f072d0fa67eda4ac14b --hash=sha256:62c60aec739ed00124573cce1178138fd690c7676352d67a37328c1cf51d7468' \
        'pydantic==2.14.1 --hash=sha256:9195d967ec791692a04438115466764fb8b9a27b31f14a760437694f40d6b454' \
        'pydantic-core==2.50.1 --hash=sha256:c18db21573bd2c6489f9a544b7499f0df2853958c568e5e783536ee1f690af41 --hash=sha256:93ba4e9d8210d941c200431a56b2c0400b131865947903937ed3ec5404307d2e' \
        'pydantic-settings==2.16.0 --hash=sha256:7e73acf7f61936a15e5a3b6eedaea29f133357faf7272f2607ba479b049dd7f2' \
        'python-dateutil==2.9.0.post0 --hash=sha256:a8b2bc7bffae282281c8140a97d3aa9c14da0b136dfe83f850eea9a5f7470427' \
        'python-dotenv==1.2.4 --hash=sha256:42269a8a5b3fd54ffa6f3d84b18abed50064717576b4ecf03dc4a55d8aa04fdc' \
        'pyyaml==6.0.3 --hash=sha256:9149cad251584d5fb4981be1ecde53a1ca46c891a79788c0df828d2f166bda28 --hash=sha256:ba1cc08a7ccde2d2ec775841541641e4548226580ab850948cbfda66a1befcdc' \
        'referencing==0.37.0 --hash=sha256:381329a9f99628c9069361716891d34ad94af76e461dcb0335825aecc7692231' \
        'regex==2026.9.29 --hash=sha256:f93bc1c3486ef3747e07c9d7c1d0a147b8fbaab975f80e348aed6f71309dfaca --hash=sha256:39ab5894d971f9ac68baa6eca5c50387db579cfcacf36ae8df3feceb1815e6d0' \
        'requests==2.34.2 --hash=sha256:2a0d60c172f83ac6ab31e4554906c0f3b3588d37b5cb939b1c061f4907e278e0' \
        'rpds-py==2026.9.1 --hash=sha256:2693b2728bbcc48d09a981a356954b0c47c53ff25b545856f28a889ea619f69a --hash=sha256:addeda51556dac7c1a2f14cda62db8b621cd12afba3091d03a96c72932387eab' \
        's3transfer==0.19.3 --hash=sha256:24eb7535804306355e31c952a90022bf5b2f9d760f9a11062c7493a217c08553' \
        'six==1.17.0 --hash=sha256:4721f391ed90541fddacab5acf947aa0d3dc7d27b2e1e8eda2be8970586c3274' \
        'sniffio==1.3.1 --hash=sha256:2f6da418d1f1e0fddd844478f41680e794e6051915791a034ff65e5f100525a2' \
        'tiktoken==0.14.0 --hash=sha256:7db45b98e94adf4173a5cd7422b150999a7ee11ff847783a14f6e1b80cc38cb6 --hash=sha256:7896eea257fe497a2b7134474d909156c6744ce8da35bce88011a960e008aa0d' \
        'tokenizers==0.23.3 --hash=sha256:ec82e80e65a862275b97c3d90b7a523df8d9519ee48aeb4e9625b2cc909274e0 --hash=sha256:376851d22bcf9d650a5c3090bb83e6cf9e895fbf0595369fa4cd43c1f69b5f87' \
        'tqdm==4.70.1 --hash=sha256:c293e525e6fef9c20e8728fd4612df02a0aa31bb5fe91ecd93e123b1b7bffa73' \
        'typing-extensions==4.16.0 --hash=sha256:481caa481374e813c1b176ada14e97f1f67a4539ce9cfeb3f350d78d6370c2e8' \
        'typing-inspection==0.4.4 --hash=sha256:65b8397ba37ccbce054456aaccddfc91e6e3083c92824df348d96ca832f3f147' \
        'urllib3==2.8.0 --hash=sha256:0cf3cae568d36aa9576b28dfb35f11328f1cb974ca7647d9475ebb86c75ac6e3' \
        'yarl==1.25.1 --hash=sha256:4d781294bb815ecb5ea57ff6bbf8038e0a31a95fdf3e1788f66e0dc100d64b58 --hash=sha256:c6f117789d22dce188e5754e8bc65b7e6ebf8cb73963b9fa761f672a5883769d --hash=sha256:681c758b0490f9e96b78e5fa8e8dc6e648e9185bb6eaebe73183c33ea0c445f3' \
        'zipp==4.1.1 --hash=sha256:8979f52d874162f485ff2981e3891f3a3317b7a3dd43ff1e1775b9304f307a9c' \
        > /opt/rewardkit-lock.txt; \
    uv venv -q /tmp/rewardkit-venv; \
    uv pip install -q --python /tmp/rewardkit-venv/bin/python --require-hashes -r /opt/rewardkit-lock.txt; \
    rm -rf /tmp/rewardkit-venv; \
    uvx --offline -c /opt/rewardkit-lock.txt --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-cache /opt/rewardkit-lock.txt
# The original (starting) code for the judge's before/after diff and the licence and workflow checks. /workspace is
# empty: the delivery is uploaded there, and a missing upload must grade as an empty delivery, never as the original.
COPY --from=source /src/ /opt/original/
RUN rm -rf /opt/original/.git && mkdir -p /workspace
COPY . /tests/
RUN chmod 700 /tests && chmod 600 /tests/config.json && chmod 755 /tests/test.sh
