#!/usr/bin/env python3
"""
Reconstruct protobuf message definitions from Go binary struct tags + getter methods.

Strategy:
1. Extract all getter methods: (*MessageName).GetFieldName
2. Extract all protobuf struct tags
3. Match field names to determine which tags belong to which message
4. Use binary proximity of tags to resolve ambiguity
"""

import sys
import re
import subprocess
from collections import defaultdict
from pathlib import Path


def extract_strings(binary_path):
    """Extract all strings from binary."""
    result = subprocess.run(
        ["strings", binary_path], capture_output=True, text=True
    )
    return result.stdout.splitlines()


def extract_getters(lines):
    """Extract Go getter methods: google3/...(*MessageName).GetFieldName"""
    getter_re = re.compile(
        r"google3/[^.]+\.proto\.\(\*(\w+)\)\.Get(\w+)"
        r"|"
        r"google3/third_party/jetski/\w+/\w+_go_proto\.\(\*(\w+)\)\.Get(\w+)"
        r"|"
        r"google3/third_party/jetski/[^.]+\.\(\*(\w+)\)\.Get(\w+)"
    )

    messages = defaultdict(set)
    for line in lines:
        # More general pattern
        m = re.search(r'\.\(\*(\w+)\)\.(Get|Set)(\w+)', line)
        if m and ('jetski' in line or 'cloudcode' in line or 'v1internal' in line or 'codeium' in line):
            msg_name = m.group(1)
            field_getter = m.group(3)
            method_type = m.group(2)
            # Convert PascalCase getter to snake_case field name
            field_name = re.sub(r'(?<!^)(?=[A-Z])', '_', field_getter).lower()
            pkg = ""
            if "codeium_common" in line:
                pkg = "exa.codeium_common_pb"
            elif "api_server" in line:
                pkg = "exa.api_server_pb"
            elif "language_server" in line:
                pkg = "exa.language_server_pb"
            elif "product_analytics" in line:
                pkg = "exa.product_analytics_pb"
            elif "seat_management" in line:
                pkg = "exa.seat_management_pb"
            elif "extension_server" in line:
                pkg = "exa.extension_server_pb"
            elif "browser" in line:
                pkg = "exa.browser_pb"
            elif "cascade_plugins" in line:
                pkg = "exa.cascade_plugins_pb"
            elif "user_analytics" in line:
                pkg = "exa.user_analytics_pb"
            elif "v1internal" in line:
                pkg = "google.internal.cloud.code.v1internal"
            elif "cortex" in line:
                pkg = "exa.cortex_pb"
            elif "prompt" in line:
                pkg = "exa.prompt_pb"
            elif "opensearch" in line:
                pkg = "exa.opensearch_clients_pb"
            elif "chat_client_server" in line:
                pkg = "exa.chat_client_server_pb"
            elif "telemetry" in line:
                pkg = "devtools.jetski.telemetry"
            else:
                pkg = "unknown"

            full_name = f"{pkg}.{msg_name}" if pkg else msg_name
            if method_type == "Get":
                messages[full_name].add(field_name)

    return messages


def extract_proto_tags(lines):
    """Extract protobuf struct tags with their binary context."""
    tag_re = re.compile(
        r'protobuf:"(\w+),(\d+),(opt|rep|req)(?:,packed)?'
        r',name=(\w+)(?:,json=(\w+))?(?:,proto3)?'
        r'(?:,enum=([^"]+))?'
        r'(?:,oneof)?'
    )

    tags = []
    for i, line in enumerate(lines):
        for m in tag_re.finditer(line):
            wire_type = m.group(1)
            field_num = int(m.group(2))
            cardinality = m.group(3)
            name = m.group(4)
            json_name = m.group(5)
            enum_type = m.group(6)

            prefix = line[:m.start()]
            go_field_name = ""
            fn_match = re.search(r'(\w+)\s*$', prefix)
            if fn_match:
                go_field_name = fn_match.group(1)

            tags.append({
                "wire_type": wire_type,
                "field_num": field_num,
                "cardinality": cardinality,
                "name": name,
                "json_name": json_name or name,
                "enum_type": enum_type,
                "go_field": go_field_name,
                "line_idx": i,
                "raw": line,
            })

    return tags


def match_tags_to_messages(messages, tags):
    """Match protobuf tags to messages using getter method field names."""
    tag_by_name = defaultdict(list)
    for tag in tags:
        tag_by_name[tag["name"]].append(tag)

    message_fields = {}

    for msg_full_name, field_names in messages.items():
        msg_name = msg_full_name.split(".")[-1]
        fields = {}

        for field_name in field_names:
            candidates = tag_by_name.get(field_name, [])
            if len(candidates) == 1:
                fields[field_name] = candidates[0]
            elif len(candidates) > 1:
                # Use "reflect:unexport" as a hint for which package
                # For now, pick the one with the smallest field number (most likely the primary)
                # and annotate as ambiguous
                fields[field_name] = {
                    "ambiguous": True,
                    "candidates": candidates,
                    "best": candidates[0],
                }

        message_fields[msg_full_name] = fields

    return message_fields


PRIORITY_MESSAGES = [
    "exa.codeium_common_pb.Metadata",
    "exa.codeium_common_pb.UserStatus",
    "google.internal.cloud.code.v1internal.ClientMetadata",
    "google.internal.cloud.code.v1internal.UserContext",
    "google.internal.cloud.code.v1internal.IDEContext",
    "google.internal.cloud.code.v1internal.GenerateContentRequest",
    "google.internal.cloud.code.v1internal.RecordClientEventRequest",
    "google.internal.cloud.code.v1internal.RecordCodeAssistMetricsRequest",
    "exa.product_analytics_pb.RecordAnalyticsEventRequest",
    "exa.browser_pb.AgentMousePosition",
    "exa.browser_pb.SerializablePageState",
    "exa.api_server_pb.CortexStep",
]


def format_wire_type(tag):
    """Convert wire type + enum to proto type string."""
    wt = tag["wire_type"] if isinstance(tag, dict) and "wire_type" in tag else "bytes"
    enum_type = tag.get("enum_type", None) if isinstance(tag, dict) else None

    if enum_type:
        return enum_type
    type_map = {
        "varint": "int64",
        "fixed32": "fixed32",
        "fixed64": "fixed64",
        "bytes": "string",
    }
    return type_map.get(wt, wt)


def main():
    binary_path = sys.argv[1] if len(sys.argv) > 1 else None
    if not binary_path:
        print("Usage: python reconstruct_protos.py <go-binary>", file=sys.stderr)
        sys.exit(1)

    print(f"Extracting strings from: {binary_path}", file=sys.stderr)
    lines = extract_strings(binary_path)
    print(f"Total strings: {len(lines)}", file=sys.stderr)

    print("Extracting getter methods...", file=sys.stderr)
    messages = extract_getters(lines)
    print(f"Found {len(messages)} message types with getters", file=sys.stderr)

    print("Extracting protobuf struct tags...", file=sys.stderr)
    tags = extract_proto_tags(lines)
    print(f"Found {len(tags)} protobuf tags", file=sys.stderr)

    print("Matching tags to messages...", file=sys.stderr)
    message_fields = match_tags_to_messages(messages, tags)

    # Output
    print("\n" + "=" * 80)
    print("RECONSTRUCTED PROTOBUF MESSAGES")
    print("=" * 80)

    # Priority messages first
    printed = set()
    for msg_name in PRIORITY_MESSAGES:
        if msg_name in message_fields:
            printed.add(msg_name)
            print(f"\n// === {msg_name} ===")
            print(f"message {msg_name.split('.')[-1]} {{")

            fields = message_fields[msg_name]
            sorted_fields = []
            for fname, tag_info in fields.items():
                if isinstance(tag_info, dict) and "ambiguous" in tag_info:
                    for c in tag_info["candidates"]:
                        sorted_fields.append((c["field_num"], fname, c, True))
                elif isinstance(tag_info, dict):
                    sorted_fields.append((tag_info["field_num"], fname, tag_info, False))

            sorted_fields.sort(key=lambda x: x[0])

            for fnum, fname, tag, is_ambig in sorted_fields:
                type_str = format_wire_type(tag)
                prefix = "repeated " if tag.get("cardinality") == "rep" else ""
                ambig_note = "  // AMBIGUOUS - multiple matches" if is_ambig else ""
                print(f"  {prefix}{type_str} {fname} = {fnum};{ambig_note}")

            print("}")

    # All other messages
    print("\n\n// === OTHER MESSAGES ===")
    for msg_name in sorted(message_fields.keys()):
        if msg_name in printed:
            continue
        fields = message_fields[msg_name]
        if not fields:
            continue

        print(f"\n// {msg_name}")
        print(f"message {msg_name.split('.')[-1]} {{")

        sorted_fields = []
        for fname, tag_info in fields.items():
            if isinstance(tag_info, dict) and "ambiguous" in tag_info:
                best = tag_info["candidates"][0]
                sorted_fields.append((best["field_num"], fname, best, True))
            elif isinstance(tag_info, dict):
                sorted_fields.append((tag_info["field_num"], fname, tag_info, False))

        sorted_fields.sort(key=lambda x: x[0])

        for fnum, fname, tag, is_ambig in sorted_fields:
            type_str = format_wire_type(tag)
            prefix = "repeated " if tag.get("cardinality") == "rep" else ""
            ambig_note = "  // AMBIGUOUS" if is_ambig else ""
            print(f"  {prefix}{type_str} {fname} = {fnum};{ambig_note}")

        print("}")

    # Summary
    print("\n\n// === SUMMARY ===")
    print(f"// Total messages found: {len(messages)}")
    print(f"// Total protobuf tags: {len(tags)}")
    for msg_name in sorted(messages.keys()):
        field_count = len(messages[msg_name])
        mapped = len(message_fields.get(msg_name, {}))
        print(f"//   {msg_name}: {field_count} getters, {mapped} tags matched")


if __name__ == "__main__":
    main()
