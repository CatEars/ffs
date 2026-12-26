# Flobe

Flat Object Encoding - A dead simple, and specialized, encoding.

Flobe supports basic primitives like integers of up to 64-bit sizes, it supports strings, booleans, and byte strings.

Flobe supports two types of objects. Plain objects. Think key-value store. The other object it supports is arrays of objects. Nested objects are NOT supported.

```js
// OKAY!
{
    "value": 1
    "truth": true
}

// ALSO OKAY!
[
    {
        "stringyValue": "s"
    },
    {
        "byteValue": [0xff, 0xff, 0xff, 0xff]
    }
]

// NOT OKAY
{
    "nested": {
        // ERROR
    }
}

// ALSO NOT OKAY
[
    {
        "nested": {
            // ERROR
        }
    }
]
```
