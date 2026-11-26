#!/usr/bin/env bash

set -eu

: "${RUN_MIGRATION:=false}"
: "${RUN_APP:=true}"

java $JAVA_OPTS -jar *-allinone.jar waitOnDependencies

if [ "$RUN_MIGRATION" == "true" ]; then
  java $JAVA_OPTS -jar *-allinone.jar db migrate
fi

if [ "$RUN_APP" == "true" ]; then
  java $JAVA_OPTS -jar *-allinone.jar server
fi

exit 0
