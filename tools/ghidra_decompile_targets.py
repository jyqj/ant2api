#@category Analysis
#@description Decompile target functions for Antigravity reverse engineering

from ghidra.app.decompiler import DecompInterface
from ghidra.util.task import ConsoleTaskMonitor

TARGET_FUNCTIONS = [
    "metadata_provider.Initialize",
    "metadata_provider.newMetadataProvider",
    "metadata_provider.updateMetadata",
    "metadata_provider.(*MetadataProvider).GetMetadata",
    "metadata_provider.(*MetadataProvider).SafeGetMetadata",
    "codeassistclient.buildClientMetadata",
    "codeassistclient.setHeaders",
    "codeassistclient.BuildGenerateContentRequest",
    "codeassistclient.postCodeAssistBackendRequest",
    "codeassistclient.sendStreamRequest",
    "codeassistclient.getOAuth2Config",
]

PARTIAL_MATCHES = [
    "metadata_provider",
    "buildClientMetadata",
    "setHeaders",
    "BuildGenerateContentRequest",
    "device_fingerprint",
    "DeviceFingerprint",
    "fingerprint",
    "postCodeAssistBackend",
    "sendStreamRequest",
    "getOAuth2Config",
    "Initialize",
    "updateMetadata",
    "GetMetadata",
    "SafeGetMetadata",
    "newMetadataProvider",
    "setUpMetadataProvider",
]

OUTPUT_FILE = "/tmp/ghidra_decompiled_targets.txt"

monitor = ConsoleTaskMonitor()
decomp = DecompInterface()
decomp.openProgram(currentProgram)

fm = currentProgram.getFunctionManager()
all_funcs = fm.getFunctions(True)

matched = {}
for func in all_funcs:
    name = func.getName(True)
    for target in TARGET_FUNCTIONS:
        if target in name and target not in matched:
            matched[target] = func
            break
    else:
        for partial in PARTIAL_MATCHES:
            if partial.lower() in name.lower():
                key = "partial:" + name
                if key not in matched:
                    matched[key] = func
                break

with open(OUTPUT_FILE, "w") as f:
    f.write("=" * 80 + "\n")
    f.write("Antigravity language_server Ghidra Decompilation Results\n")
    f.write("=" * 80 + "\n\n")

    exact_keys = [k for k in matched if not k.startswith("partial:")]
    partial_keys = [k for k in matched if k.startswith("partial:")]

    f.write("--- EXACT MATCHES ({}) ---\n\n".format(len(exact_keys)))
    for key in sorted(exact_keys):
        func = matched[key]
        f.write("-" * 60 + "\n")
        f.write("Function: {}\n".format(func.getName(True)))
        f.write("Address:  {}\n".format(func.getEntryPoint()))
        f.write("Size:     {} bytes\n".format(func.getBody().getNumAddresses()))
        f.write("-" * 60 + "\n")
        result = decomp.decompileFunction(func, 120, monitor)
        if result.depiledFunction():
            f.write(result.getDecompiledFunction().getC() + "\n\n")
        else:
            f.write("[DECOMPILATION FAILED]\n\n")

    f.write("\n--- PARTIAL MATCHES ({}) ---\n\n".format(len(partial_keys)))
    for key in sorted(partial_keys):
        func = matched[key]
        name = func.getName(True)
        size = func.getBody().getNumAddresses()
        if size > 50000:
            f.write("SKIP (too large: {} bytes): {}\n".format(size, name))
            continue
        f.write("-" * 60 + "\n")
        f.write("Function: {}\n".format(name))
        f.write("Address:  {}\n".format(func.getEntryPoint()))
        f.write("Size:     {} bytes\n".format(size))
        f.write("-" * 60 + "\n")
        result = decomp.decompileFunction(func, 120, monitor)
        if result.depiledFunction():
            f.write(result.getDecompiledFunction().getC() + "\n\n")
        else:
            f.write("[DECOMPILATION FAILED]\n\n")

    f.write("\n\n--- FUNCTION LISTING (all metadata_provider / codeassistclient) ---\n\n")
    all_funcs2 = fm.getFunctions(True)
    for func in all_funcs2:
        name = func.getName(True)
        if "metadata_provider" in name.lower() or "codeassistclient" in name.lower() or "clientmetadata" in name.lower():
            f.write("  {} @ {}\n".format(name, func.getEntryPoint()))

print("Done! Output written to " + OUTPUT_FILE)
print("Exact matches: {}".format(len(exact_keys)))
print("Partial matches: {}".format(len(partial_keys)))
