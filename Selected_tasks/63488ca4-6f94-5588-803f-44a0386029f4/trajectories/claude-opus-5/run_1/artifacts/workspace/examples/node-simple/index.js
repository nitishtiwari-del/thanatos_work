import { fileURLToPath } from "node:url";

import { Dotenv } from "dotenv-java";

// The .env file sits next to this example, so point dotenv at this directory
// instead of the working directory the example is started from.
const directory = fileURLToPath(new URL(".", import.meta.url));

const dotenv = Dotenv.configure().directory(directory).load();

console.log(dotenv.get("MY_ENV_VAR1"));
console.log(dotenv.get("MY_ENV_VAR2"));
console.log(dotenv.get("MISSING_ENV_VAR", "a default value"));

for (const entry of dotenv.entries(Dotenv.Filter.DECLARED_IN_ENV_FILE)) {
  console.log(`${entry.getKey()} -> ${entry.getValue()}`);
}
