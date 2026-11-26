# Node example (simple)

Loads the [`.env`](.env) file next to this example and prints a few of its values.

The example imports the library by its package name, which resolves to this
repository through the package's `exports` field:

```javascript
import { Dotenv } from "dotenv-java";
```

## Run

From the repository root:

```shell
node examples/node-simple/index.js
```
