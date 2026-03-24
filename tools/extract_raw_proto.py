#!/usr/bin/env python3
"""
Extract raw (uncompressed) FileDescriptorProto blobs from a Go binary.

Go protobuf v2 stores file descriptors as raw bytes that start with
field 1 (name) = wire type 2 (length-delimited), followed by the proto file path.
"""

import sys
import re
from pathlib import Path

try:
    from google.protobuf import descriptor_pb2
except ImportError:
    print("ERROR: pip install protobuf", file=sys.stderr)
    sys.exit(1)

from google.protobuf.descriptor import FieldDescriptor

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


def format_field(field, indent=2):
    prefix = " " * indent
    type_name = WIRE_TYPE_NAMES.get(field.type, f"unknown({field.type})")

    if field.type in (FieldDescriptor.TYPE_MESSAGE, FieldDescriptor.TYPE_ENUM):
        type_str = field.type_name.lstrip(".")
    else:
        type_str = type_name

    oneof_comment = ""
    if field.HasField("oneof_index"):
        oneof_comment = f"  // oneof index={field.oneof_index}"

    label_prefix = "repeated " if field.label == FieldDescriptor.LABEL_REPEATED else ""
    return f"{prefix}{label_prefix}{type_str} {field.name} = {field.number};{oneof_comment}"


def format_enum(enum_desc, indent=2):
    prefix = " " * indent
    lines = [f"{prefix}enum {enum_desc.name} {{"]
    for v in enum_desc.value:
        lines.append(f"{prefix}  {v.name} = {v.number};")
    lines.append(f"{prefix}}}")
    return "\n".join(lines)


def format_message(msg, indent=0):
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

    regular_fields = [f for f in msg.field if not f.HasField("oneof_index")]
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
    prefix = " " * indent
    lines = [f"{prefix}service {svc.name} {{"]
    for method in svc.method:
        cs = method.client_streaming
        ss = method.server_streaming
        in_type = method.input_type.split(".")[-1]
        out_type = method.output_type.split(".")[-1]
        in_str = f"stream {in_type}" if cs else in_type
        out_str = f"stream {out_type}" if ss else out_type
        lines.append(f"{prefix}  rpc {method.name}({in_str}) returns ({out_str});")
    lines.append(f"{prefix}}}")
    return "\n".join(lines)


def format_proto(fdp):
    lines = ['syntax = "proto3";', ""]
    if fdp.package:
        lines.extend([f"package {fdp.package};", ""])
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


KNOWN_PROTOS = [
    b"third_party/jetski/codeium_common_pb/codeium_common.proto",
    b"third_party/jetski/api_server_pb/api_server.proto",
    b"third_party/jetski/language_server_pb/language_server.proto",
    b"third_party/jetski/browser_pb/browser.proto",
    b"third_party/jetski/product_analytics_pb/product_analytics.proto",
    b"third_party/jetski/seat_management_pb/seat_management.proto",
    b"third_party/jetski/extension_server_pb/extension_server.proto",
    b"third_party/jetski/cascade_plugins_pb/cascade_plugins.proto",
    b"third_party/jetski/user_analytics_pb/user_analytics.proto",
    b"third_party/jetski/opensearch_clients_pb/opensearch_clients.proto",
    b"third_party/jetski/cortex_pb/cortex.proto",
    b"third_party/jetski/prompt_pb/prompt.proto",
    b"third_party/jetski/chat_pb/chat.proto",
    b"third_party/jetski/eval_pb/eval.proto",
    b"third_party/jetski/index_pb/index.proto",
    b"third_party/jetski/trainer_pb/config.proto",
    b"third_party/jetski/diff_action_pb/diff_action.proto",
    b"third_party/jetski/jetski_cortex_pb/jetski_cortex.proto",
    b"third_party/jetski/chat_client_server_pb/chat_client_server.proto",
    b"third_party/jetski/opensearch_index_pb/opensearch_index.proto",
    b"third_party/jetski/model_management_pb/model_management.proto",
    b"third_party/jetski/reactive_component_pb/reactive_component.proto",
    b"third_party/jetski/unified_state_sync_pb/unified_state_sync.proto",
    b"third_party/jetski/code_edit/code_edit_pb/code_edit.proto",
    b"third_party/jetski/context_module_pb/context_module.proto",
    b"google/internal/cloud/code/v1internal/cloudcode.proto",
    b"google/internal/cloud/code/v1internal/prediction_service.proto",
    b"google/internal/cloud/code/v1internal/jetski_service.proto",
    b"google/internal/cloud/code/v1internal/credits.proto",
    b"google/internal/cloud/code/v1internal/metrics.proto",
    b"google/internal/cloud/code/v1internal/model_configs.proto",
    b"google/internal/cloud/code/v1internal/onboarding.proto",
    b"google/internal/cloud/code/v1internal/remote_context.proto",
    b"devtools/jetski/telemetry/telemetry.proto",
    b"devtools/jetski/telemetry/extensions/common.proto",
    b"devtools/jetski/telemetry/extensions/cortex_metrics.proto",
    b"devtools/jetski/telemetry/extensions/cortex_trajectory.proto",
    b"devtools/jetski/telemetry/extensions/cortex_trajectory_step.proto",
    b"devtools/jetski/telemetry/extensions/analytics_event_metadata.proto",
    b"devtools/jetski/telemetry/extensions/completions_metadata.proto",
    b"devtools/jetski/telemetry/extensions/error_trace_metadata.proto",
    b"devtools/jetski/telemetry/extensions/feedback_metadata.proto",
    b"devtools/jetski/telemetry/extensions/command_usage_metadata.proto",
    b"devtools/jetski/telemetry/extensions/cortex_execution_metadata.proto",
    b"devtools/jetski/telemetry/extensions/cortex_generator_metadata.proto",
    b"devtools/jetski/telemetry/extensions/trajectory_segment_analytics_metadata.proto",
    b"devtools/jetski/telemetry/extensions/trajectory_segment_events_metadata.proto",
    b"devtools/jetski/telemetry/extensions/read_url_content.proto",
    b"devtools/jetski/telemetry/extensions/observability_data.proto",
    b"devtools/jetski/telemetry/extensions/state_initialization_data.proto",
    b"google/cloud/aiplatform/master/prediction_service.proto",
    b"google/cloud/aiplatform/master/content.proto",
    b"google/cloud/aiplatform/master/tool.proto",
    b"google/cloud/aiplatform/master/types.proto",
    b"google/cloud/aiplatform/master/auth.proto",
]


def find_proto_at_name(data, proto_name_bytes):
    """
    Search for a FileDescriptorProto by finding its name string in the binary.
    FileDescriptorProto.name is field 1, wire type 2 (LEN).
    So the encoding is: 0x0a <varint length> <name bytes>
    """
    name_len = len(proto_name_bytes)
    if name_len < 128:
        header = bytes([0x0a, name_len]) + proto_name_bytes
    else:
        header = bytes([0x0a, (name_len & 0x7F) | 0x80, name_len >> 7]) + proto_name_bytes

    results = []
    start = 0
    while True:
        idx = data.find(header, start)
        if idx == -1:
            break

        for size in [512, 2048, 8192, 32768, 131072, 524288]:
            chunk = data[idx : idx + min(size, len(data) - idx)]
            try:
                fdp = descriptor_pb2.FileDescriptorProto()
                fdp.ParseFromString(chunk)
                if fdp.name == proto_name_bytes.decode("utf-8"):
                    if fdp.message_type or fdp.service or fdp.enum_type:
                        results.append((idx, fdp, size))
                        break
            except Exception:
                continue

        start = idx + 1

    return results


def main():
    binary_path = sys.argv[1] if len(sys.argv) > 1 else None
    if not binary_path:
        print("Usage: python extract_raw_proto.py <go-binary>", file=sys.stderr)
        sys.exit(1)

    print(f"Reading binary: {binary_path}", file=sys.stderr)
    data = Path(binary_path).read_bytes()
    print(f"Binary size: {len(data):,} bytes", file=sys.stderr)

    out_dir = Path("extracted_protos")
    out_dir.mkdir(exist_ok=True)

    all_results = []

    for proto_name in KNOWN_PROTOS:
        name_str = proto_name.decode("utf-8")
        print(f"  Searching: {name_str}...", file=sys.stderr, end="")
        matches = find_proto_at_name(data, proto_name)
        if matches:
            best = max(matches, key=lambda x: len(x[1].message_type) + len(x[1].service))
            offset, fdp, size = best
            msg_count = len(fdp.message_type)
            svc_count = len(fdp.service)
            enum_count = len(fdp.enum_type)
            print(
                f" FOUND at {offset:#010x} (msgs={msg_count}, svcs={svc_count}, enums={enum_count})",
                file=sys.stderr,
            )
            all_results.append((offset, fdp))

            safe_name = name_str.replace("/", "_") 
            if not safe_name.endswith(".proto"):
                safe_name += ".proto"
            out_path = out_dir / safe_name
            out_path.write_text(format_proto(fdp))
        else:
            print(" not found", file=sys.stderr)

    print(f"\nTotal: {len(all_results)} proto files extracted", file=sys.stderr)
    print(f"Output: {out_dir}/", file=sys.stderr)

    print("\n" + "=" * 80)
    print("EXTRACTED PROTO DEFINITIONS (sorted by file name)")
    print("=" * 80)

    for offset, fdp in sorted(all_results, key=lambda x: x[1].name):
        print(f"\n// ========== {fdp.name} (offset {offset:#010x}) ==========")
        print(format_proto(fdp))


if __name__ == "__main__":
    main()
