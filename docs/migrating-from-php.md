# Migrating from PHP

In PHP, `$service->expect('{urn:book}title', $xml)` checks the root before returning its value. The [first example](getting-started.md) shows the equivalent in Go.

| PHP | Go |
| --- | --- |
| `new-Service` | `NewService` |
| `parse` | `Parse` |
| `expect` | `Expect` |
| `getReader` | `GetReader` |
| `getWriter` | `GetWriter` |
| `write` | `Write` |
| `parseInnerTree` | `ParseInnerTree` |
| `parseGetElements` | `ParseGetElements` |
| `parseCurrentElement` | `ParseCurrentElement` |
| `getClark` | `GetClark` |
| `parseAttributes` | `ParseAttributes` |
| `mixedContent` | `MixedContent` |
| `readText` | `ReadText` |
| `keyValue` | `KeyValue` |
| `enum` | `Enum` |
| `repeatingElements` | `RepeatingElements` |
| `functionCaller` | `FunctionCaller` |
| `mapValueObject` | `MapValueObject` |
| `writeValueObject` | `WriteValueObject` |
| `elementMap` | `ElementMap` |
| `namespaceMap` | `NamespaceMap` |
| `classMap` | `ClassMap` |
| `pushContext` | `PushContext` |
| `popContext` | `PopContext` |
| `contextUri` | `ContextURI` |
| `Uri` | `ReadURI` |
| `XmlFragment` | `ReadFragment` |
| `Cdata` | `Cdata` |
| `writeElement` | `WriteElement` |
| `writeAttributes` | `WriteAttributes` |
| `startElement` | `StartElement` |
| `endElement` | `EndElement` |
| `parseClarkNotation` | `ParseClarkNotation` |

For a root name and attributes as well as a value, obtain a reader and call its parse method. A callback receives a reader scoped to one element. Returning from the callback finishes that element. Plain element names match only the empty namespace. Unqualified attribute names stay plain.

## Differences from PHP

- Use explicit limits and a fixed set of encodings. DTDs and arbitrary libxml flags are disabled.
- Native errors preserve stream failures and report limits instead of exposing libxml error arrays.
- Detached fragments restore inherited bindings. Nested markup keeps its original spelling instead of libxml normalization.
- Explicit field lists and typed constructors replace PHP property reflection.
- The caller supplies parameter names and order explicitly.
- URI resolution uses the native URL library, which can normalize escapes and host names differently.
- Go maps are sorted. Use ordered pairs or elements to preserve PHP insertion order.
- The whole document is checked before any callback runs. A namespace that is not a valid URI is accepted.
- An ampersand in a namespace stays `&`. PHP returns `&#38;`.
- A function caller skips children of other namespaces with everything in them. PHP can stop early there.
- The writer refuses characters that XML 1.0 does not allow.
- Element and attribute names follow the fourth edition of XML 1.0, as in `encoding/xml`.
