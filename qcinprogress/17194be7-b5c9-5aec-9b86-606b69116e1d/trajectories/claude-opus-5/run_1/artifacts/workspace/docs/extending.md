# Extending Schema

For simple cases where you want to reuse common schema configurations, creating and passing
around instances works great.

```java
import org.yup.*;
import org.yup.js.*;

/** A string that must be there, and that defaults to the empty string. */
static Schema requiredString() {
  return (Schema) Yup.string().required().defaultMethod("");
}

/** A date schema that falls back to a parser of your own. */
static Schema dateOrEpochSeconds() {
  return Yup.date().transform(JSFunction.of("", (self, args) -> {
    Object value = JSFunction.arg(args, 0);
    Object original = JSFunction.arg(args, 1);
    Schema schema = (Schema) JSFunction.arg(args, 2);
    if (schema.isType(value)) return value;
    double seconds = JS.toNumber(original);
    return Double.isNaN(seconds) ? DateSchema.INVALID_DATE : JSDate.ofTime(seconds * 1000);
  }));
}
```

Schemas are immutable, so each can be configured further without changing the original.

## Extending a schema with new methods

`Yup.addMethod()` adds a method to the prototype of a schema type, which makes it available to
every schema of that type, and to the schema expressions of the `yup` command:

```java
Yup.addMethod(Yup.schemaType("date"), "format", JSFunction.of("format", (self, args) -> {
  Schema schema = (Schema) self;
  Object formats = JSFunction.arg(args, 0);
  return schema.transform(JSFunction.of("", (transformSelf, transformArgs) -> {
    // ... parse the original value with the formats
    return JSFunction.arg(transformArgs, 0);
  }));
}));

// A date schema now has the method:
Object schema = Yup.date().proto().lookup("format").call(Yup.date(), formats);
```

The first argument of `addMethod` is the schema type, which `Yup.schemaType(name)` answers for
`mixed`, `string`, `number`, `boolean`, `bool`, `date`, `object`, `array`, `tuple` and the schema
classes (`Schema`, `MixedSchema`, `StringSchema` and the rest). A method added to `Schema`
reaches every schema. `addMethod` refuses a name that the type already has, and it refuses the
`lazy` factory and the `Lazy` class, whose prototypes are not schemas.

## Schemas of your own

A new schema type is a subclass of `Schema`. It tells the base class its type name and its type
check, adds its transforms in the constructor, and adds the methods it wants to its prototype.

```java
public final class WordSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  public WordSchema() {
    super("word", (schema, value) -> value instanceof String && !((String) value).isEmpty(),
        null);
    withMutation(schema -> {
      transform(JSFunction.of("", (self, args) -> {
        Object value = JSFunction.arg(args, 0);
        return value instanceof String ? ((String) value).trim() : value;
      }));
      return null;
    });
  }

  private WordSchema(boolean shell) {
    super();
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** Clones need an instance with no initialisation of its own. */
  @Override
  protected Schema shell() {
    return new WordSchema(true);
  }
}
```

A subclass that keeps fields of its own copies them in `clone`, as `ObjectSchema` and
`ArraySchema` do, and overrides `castInternal` or `validateInternal` when it has to look inside
the value.

For a simpler case, the `mixed` factory already takes a type name and a check:

```java
MixedSchema word = Yup.mixed(JSObject.of(
    "type", "word",
    "check", JSFunction.of("", (self, args) -> JSFunction.arg(args, 0) instanceof String)));
```
