#!/usr/bin/env python3
"""
Extract protobuf FileDescriptorProto blobs from a Go binary.

Go protobuf v2 embeds gzip-compressed FileDescriptorProto blobs.
We scan for gzip magic bytes (1f 8b) and try to decompress + decode each as a FileDescriptorProto.
"""

import sys
import gzip
import io
import struct
from pathlib import Path

try:
    from google.protobuf import descriptor_pb2
    from google.protobuf.descriptor import FieldDescriptor
except ImportError:
    print("ERROR: pip install protobuf", file=sys.stderr)
    sys.exit(1)

WIRE_TYPE_NAMES = {
    FieldDescriptor.TYPE_DOUBLE: "double",
    FieldDescriptor.TYPE_FLOAT: "float",
    FieldDescriptor.TYPE_INT64: "int64",
    FieldDescriptor.TYPE_UINT64: "uint64",
    FieldDescriptor.TYPE_INT32: "int32",
    FieldDescriptor.TYPE_FIXED64: "fixed64",
    FieldDescriptor.TYPE_FIXED32: "fixed32",
    FieldDescriptor.TYPE_BOOL: "bool",
    FieldDescriptor.TYPE_STRING: "string",
    FieldDescriptor.TYPE_GROUP: "group",
    FieldDescriptor.TYPE_MESSAGE: "message",
    FieldDescriptor.TYPE_BYTES: "bytes",
    FieldDescriptor.TYPE_UINT32: "uint32",
    FieldDescriptor.TYPE_ENUM: "enum",
    FieldDescriptor.TYPE_SFIXED32: "sfixed32",
    FieldDescriptor.TYPE_SFIXED64: "sfixed64",
    FieldDescriptor.TYPE_SINT32: "sint32",
    FieldDescriptor.TYPE_SINT64: "sint64",
}

LABEL_NAMES = {
    FieldDescriptor.LABEL_OPTIONAL: "optional",
    FieldDescriptor.LABEL_REQUIRED: "required",
    FieldDescriptor.LABEL_REPEATED: "repeated",
}


def find_gzip_blobs(data, target_protos=None):
    """Scan binary for gzip blobs that decode as FileDescriptorProto."""
    results = []
    i = 0
    total = len(data)
    checked = 0

    while i < total - 2:
        if data[i] == 0x1f and data[i + 1] == 0x8b:
            for size in [64 * 1024, 256 * 1024, 1024 * 1024]:
                chunk = data[i : i + min(size, total - i)]
                try:
                    buf = io.BytesIO(chunk)
                    with gzip.GzipFile(fileobj=buf) as gz:
                        raw = gz.read()

                    fdp = descriptor_pb2.FileDescriptorProto()
                    fdp.ParseFromString(raw)

                    if fdp.name and (
                        fdp.name.endswith(".proto")
                        or "jetski" in fdp.name
                        or "cloudcode" in fdp.name
                        or "v1internal" in fdp.name
                    ):
                        if target_protos is None or any(
                            t in fdp.name for t in target_protos
                        ):
                            results.append((i, fdp))
                            checked += 1
                            if checked % 10 == 0:
                                print(
                                    f"  Found {len(results)} protos so far (offset {i}/{total})...",
                                    file=sys.stderr,
                                )
                    break
                except Exception:
                    continue
            i += 1
        else:
            i += 1

    return results


def format_field(field, indent=2):
    """Format a single field descriptor."""
    prefix = " " * indent
    label = LABEL_NAMES.get(field.label, "")
    type_name = WIRE_TYPE_NAMES.get(field.type, f"unknown({field.type})")

    if field.type in (
        FieldDescriptor.TYPE_MESSAGE,
        FieldDescriptor.TYPE_ENUM,
    ):
        type_str = field.type_name.lstrip(".")
    else:
        type_str = type_name

    oneof_comment = ""
    if field.HasField("oneof_index"):
        oneof_comment = f"  // oneof index={field.oneof_index}"

    if label == "repeated":
        return f"{prefix}repeated {type_str} {field.name} = {field.number};{oneof_comment}"
    if label == "optional" and field.type in (
        FieldDescriptor.TYPE_MESSAGE,
        FieldDescriptor.TYPE_ENUM,
    ):
        return f"{prefix}{type_str} {field.name} = {field.number};{oneof_comment}"
    return f"{prefix}{type_str} {field.name} = {field.number};{oneof_comment}"


def format_enum(enum_desc, indent=2):
    """Format an enum descriptor."""
    prefix = " " * indent
    lines = [f"{prefix}enum {enum_desc.name} {{"]
    for v in enum_desc.value:
        lines.append(f"{prefix}  {v.name} = {v.number};")
    lines.append(f"{prefix}}}")
    return "\n".join(lines)


def format_message(msg, indent=0):
    """Format a message descriptor recursively."""
    prefix = " " * indent
    lines = [f"{prefix}message {msg.name} {{"]

    for e in msg.enum_type:
        lines.append(format_enum(e, indent + 2))
        lines.append("")

    oneofs = {}
    for i, oneof in enumerate(msg.oneof_decl):
        oneofs[i] = oneof.name

    oneof_fields = {}
    for field in msg.field:
        if field.HasField("oneof_index"):
            idx = field.oneof_index
            if idx not in oneof_fields:
                oneof_fields[idx] = []
            oneof_fields[idx].append(field)

    regular_fields = [
        f for f in msg.field if not f.HasField("oneof_index")
    ]

    for field in regular_fields:
        lines.append(format_field(field, indent + 2))

    for idx, name in sorted(oneofs.items()):
        inner_prefix = " " * (indent + 2)
        lines.append(f"{inner_prefix}oneof {name} {{")
        for field in oneof_fields.get(idx, []):
            lines.append(format_field(field, indent + 4))
        lines.append(f"{inner_prefix}}}")

    for nested in msg.nested_type:
        if not nested.options.map_entry:
            lines.append(format_message(nested, indent + 2))

    lines.append(f"{prefix}}}")
    return "\n".join(lines)


def format_service(svc, indent=0):
    """Format a service descriptor."""
    prefix = " " * indent
    lines = [f"{prefix}service {svc.name} {{"]
    for method in svc.method:
        cs = method.client_streaming
        ss = method.server_streaming
        in_type = method.input_type.split(".")[-1]
        out_type = method.output_type.split(".")[-1]
        in_str = f"stream {in_type}" if cs else in_type
        out_str = f"stream {out_type}" if ss else out_type
        lines.append(
            f"{prefix}  rpc {method.name}({in_str}) returns ({out_str});"
        )
    lines.append(f"{prefix}}}")
    return "\n".join(lines)


def format_proto(fdp):
    """Format a complete FileDescriptorProto as .proto text."""
    lines = []
    lines.append(f'syntax = "proto3";')
    lines.append("")

    if fdp.package:
        lines.append(f"package {fdp.package};")
        lines.append("")

    for dep in fdp.dependency:
        lines.append(f'import "{dep}";')
    if fdp.dependency:
        lines.append("")

    for e in fdp.enum_type:
        lines.append(format_enum(e, 0))
        lines.append("")

    for msg in fdp.message_type:
        lines.append(format_message(msg, 0))
        lines.append("")

    for svc in fdp.service:
        lines.append(format_service(svc, 0))
        lines.append("")

    return "\n".join(lines)


def main():
    binary_path = sys.argv[1] if len(sys.argv) > 1 else None
    if not binary_path:
        print(
            "Usage: python extract_proto_descriptors.py <go-binary> [filter]",
            file=sys.stderr,
        )
        sys.exit(1)

    filter_str = sys.argv[2] if len(sys.argv) > 2 else None
    target_protos = set(filter_str.split(",")) if filter_str else None

    print(f"Reading binary: {binary_path}", file=sys.stderr)
    data = Path(binary_path).read_bytes()
    print(f"Binary size: {len(data):,} bytes", file=sys.stderr)

    print("Scanning for gzip-compressed FileDescriptorProto blobs...", file=sys.stderr)
    results = find_gzip_blobs(data, target_protos)

    print(f"\nFound {len(results)} proto descriptors", file=sys.stderr)

    out_dir = Path("extracted_protos")
    out_dir.mkdir(exist_ok=True)

    for offset, fdp in results:
        safe_name = fdp.name.replace("/", "_").replace(".", "_") + ".proto"
        out_path = out_dir / safe_name

        proto_text = format_proto(fdp)
        out_path.write_text(proto_text)

        msg_count = len(fdp.message_type)
        svc_count = len(fdp.service)
        enum_count = len(fdp.enum_type)
        print(
            f"  [{offset:#010x}] {fdp.name} "
            f"(pkg={fdp.package}, msgs={msg_count}, svcs={svc_count}, enums={enum_count})",
            file=sys.stderr,
        )

    print(f"\nProto files written to: {out_dir}/", file=sys.stderr)

    print("\n\n" + "=" * 80)
    print("EXTRACTED PROTO DEFINITIONS")
    print("=" * 80)

    for offset, fdp in sorted(results, key=lambda x: x[1].name):
        print(f"\n// === File: {fdp.name} (offset {offset:#010x}) ===")
        print(format_proto(fdp))


if __name__ == "__main__":
    main()
