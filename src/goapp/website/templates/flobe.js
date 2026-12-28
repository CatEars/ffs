// ... Do not touch this line, or the first line will be commented out! ...

function unB64(b64String) {
    const cleaned = b64String.replace(/\s+/g, '');
    const binary = atob(cleaned);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
        bytes[i] = binary.charCodeAt(i);
    }
    return bytes;
}

async function unGzip(gzipBytes) {
    if (typeof DecompressionStream === 'undefined') {
        throw new Error('DecompressionStream is not supported in this environment.');
    }
    const stream = new Blob([gzipBytes]).stream().pipeThrough(new DecompressionStream('gzip'));
    const buffer = await new Response(stream).arrayBuffer();
    return new Uint8Array(buffer);
}

const FLOBE_TYPES = {
    END: 0x00,
    HEADER_ARRAY: 0x01,
    HEADER_OBJECT: 0x02,

    INT16: 0x20,
    INT32: 0x21,
    INT64: 0x22,
    UINT16: 0x23,
    UINT32: 0x24,
    UINT64: 0x25,
    STRING: 0x26,
    FLOAT32: 0x27,
    FLOAT64: 0x28,
    BOOL: 0x29,
    BYTES: 0x2a,
    SHORT_STRING: 0x2b,
};

class FlobeReader {
    constructor(bytes) {
        this.bytes = bytes;
        this.view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
        this.offset = 0;
        this.decoder = new TextDecoder('utf-8');
    }

    ensure(n) {
        if (this.offset + n > this.bytes.length) {
            throw new RangeError(`Flobe decode overflow: need ${n} bytes at offset ${this.offset}`);
        }
    }

    readByte() {
        this.ensure(1);
        return this.bytes[this.offset++];
    }

    readBool() {
        return this.readByte() !== 0x00;
    }

    readInt16() {
        this.ensure(2);
        const v = this.view.getInt16(this.offset, true);
        this.offset += 2;
        return v;
    }

    readUInt16() {
        this.ensure(2);
        const v = this.view.getUint16(this.offset, true);
        this.offset += 2;
        return v;
    }

    readInt32() {
        this.ensure(4);
        const v = this.view.getInt32(this.offset, true);
        this.offset += 4;
        return v;
    }

    readUInt32() {
        this.ensure(4);
        const v = this.view.getUint32(this.offset, true);
        this.offset += 4;
        return v;
    }

    readInt64() {
        this.ensure(8);
        const v = this.view.getBigInt64(this.offset, true);
        this.offset += 8;
        return v <= BigInt(Number.MAX_SAFE_INTEGER) && v >= BigInt(Number.MIN_SAFE_INTEGER)
            ? Number(v)
            : v; // Preserve BigInt if outside safe JS integer range
    }

    readUInt64() {
        this.ensure(8);
        const v = this.view.getBigUint64(this.offset, true);
        this.offset += 8;
        return v <= BigInt(Number.MAX_SAFE_INTEGER) ? Number(v) : v;
    }

    readFloat32() {
        this.ensure(4);
        const v = this.view.getFloat32(this.offset, true);
        this.offset += 4;
        return v;
    }

    readFloat64() {
        this.ensure(8);
        const v = this.view.getFloat64(this.offset, true);
        this.offset += 8;
        return v;
    }

    readRawBytes(length) {
        const len = typeof length === 'bigint' ? Number(length) : length;
        this.ensure(len);
        const slice = this.bytes.slice(this.offset, this.offset + len);
        this.offset += len;
        return slice;
    }

    readShortString() {
        const len = this.readUInt16();
        return this.decoder.decode(this.readRawBytes(len));
    }

    readString() {
        const len = this.readUInt64();
        return this.decoder.decode(this.readRawBytes(len));
    }

    readSchema() {
        const fields = [];
        while (true) {
            const code = this.readByte();
            if (code === FLOBE_TYPES.END) break;
            const name = this.readShortString();
            fields.push({ code, name });
        }
        return fields;
    }

    readFieldValue(code) {
        switch (code) {
            case FLOBE_TYPES.INT16:
                return this.readInt16();
            case FLOBE_TYPES.INT32:
                return this.readInt32();
            case FLOBE_TYPES.INT64:
                return this.readInt64();
            case FLOBE_TYPES.UINT16:
                return this.readUInt16();
            case FLOBE_TYPES.UINT32:
                return this.readUInt32();
            case FLOBE_TYPES.UINT64:
                return this.readUInt64();
            case FLOBE_TYPES.STRING:
                return this.readString();
            case FLOBE_TYPES.FLOAT32:
                return this.readFloat32();
            case FLOBE_TYPES.FLOAT64:
                return this.readFloat64();
            case FLOBE_TYPES.BOOL:
                return this.readBool();
            case FLOBE_TYPES.BYTES: {
                const len = this.readUInt64();
                return this.readRawBytes(len);
            }
            case FLOBE_TYPES.SHORT_STRING:
                return this.readShortString();
            default:
                throw new Error(`Unknown flobe field type: 0x${code.toString(16)}`);
        }
    }

    readRecord(schema) {
        const obj = {};
        for (const { code, name } of schema) {
            obj[name] = this.readFieldValue(code);
        }
        return obj;
    }
}

function deFlobe(bytes) {
    const reader = new FlobeReader(bytes);
    const header = reader.readByte();

    if (header === FLOBE_TYPES.HEADER_OBJECT) {
        const schema = reader.readSchema();
        return reader.readRecord(schema);
    }

    if (header === FLOBE_TYPES.HEADER_ARRAY) {
        const count = Number(reader.readUInt64());
        if (count === 0) return [];
        const schema = reader.readSchema();
        const result = new Array(count);
        for (let i = 0; i < count; i++) {
            result[i] = reader.readRecord(schema);
        }
        return result;
    }

    throw new Error(`Invalid flobe header byte: 0x${header.toString(16)}`);
}

async function readFlobeFromElement(holdingElement) {
    const el = document.querySelector(holdingElement);
    if (!el) throw new Error(`Element not found: ${holdingElement}`);
    const raw = unB64(el.textContent || '');
    const inflated = await unGzip(raw);
    return deFlobe(inflated);
}
