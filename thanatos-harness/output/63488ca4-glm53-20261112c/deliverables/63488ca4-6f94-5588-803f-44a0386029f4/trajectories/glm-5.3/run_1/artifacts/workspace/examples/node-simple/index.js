import { Dotenv } from "dotenv-java";

const dotenv = Dotenv.configure().load();

// Iterate over each environment entry
// Note: entries in the host environment override entries in .env
for (const e of dotenv.entries()) {
  console.log(e);
}

// Retrieve the value of the MY_ENV environment variable
console.log(dotenv.get("MY_ENV"));

// Retrieve the value of the MY_ENV2 environment variable or return a default value
console.log(dotenv.get("MY_ENV2", "Default Value"));
