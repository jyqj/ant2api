//Recover Go function names from gopclntab and decompile targets
//@category Analysis

import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.program.model.listing.*;
import ghidra.program.model.mem.*;
import ghidra.program.model.address.*;
import ghidra.program.model.symbol.*;
import java.io.*;
import java.util.*;

public class AGRecoverGoNames extends GhidraScript {

    private static final String OUTPUT = "/tmp/ghidra_go_recovery.txt";

    private static final String[] DECOMPILE_TARGETS = {
        "metadata_provider",
        "buildclientmetadata",
        "setheaders",
        "buildgeneratecontentrequest",
        "postcodeassistbackendrequest",
        "sendstreamrequest",
        "getoauth2config",
        "updatemetadata",
        "getmetadata",
        "safegetmetadata",
        "newmetadataprovider",
        "setupmetadataprovider",
        "device_fingerprint",
        "devicefingerprint",
        "fingerprint",
        "initialize",
        "buildcompletionsrequest",
        "buildsupercompleterequestdata",
        "recordclientevent",
        "recordcodeassistmetrics",
        "recordanalyticevent",
    };

    private long readIntN(Memory mem, Address addr, int ptrSize) throws Exception {
        if (ptrSize == 8) {
            return mem.getLong(addr);
        } else {
            return mem.getInt(addr) & 0xFFFFFFFFL;
        }
    }

    @Override
    public void run() throws Exception {
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT));
        out.println("=== Go Function Name Recovery & Decompilation ===\n");

        Memory mem = currentProgram.getMemory();
        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();

        MemoryBlock pclnBlock = null;
        for (MemoryBlock block : mem.getBlocks()) {
            if (block.getName().contains("gopcln") || block.getName().contains("gopclntab")) {
                pclnBlock = block;
                break;
            }
        }

        if (pclnBlock == null) {
            out.println("[ERROR] Could not find gopclntab block");
            out.close();
            println("ERROR: no gopclntab block found");
            return;
        }

        Address pclnStart = pclnBlock.getStart();
        out.println("pclntab @ " + pclnStart + " size=" + pclnBlock.getSize());

        int magic = mem.getInt(pclnStart);
        int minLC = mem.getByte(pclnStart.add(6)) & 0xFF;
        int ptrSize = mem.getByte(pclnStart.add(7)) & 0xFF;
        out.println("magic=0x" + Integer.toHexString(magic) + " minLC=" + minLC + " ptrSize=" + ptrSize);

        // pcHeader with ptrSize-sized fields:
        // offset 0: magic(4) pad(2) minLC(1) ptrSize(1)
        // offset 8: nfunc (ptrSize bytes)
        // offset 8+ptrSize: nfiles (ptrSize bytes)
        // offset 8+2*ptrSize: textStart (ptrSize bytes)
        // offset 8+3*ptrSize: funcnameOffset (ptrSize bytes)
        // offset 8+4*ptrSize: cuOffset (ptrSize bytes)
        // offset 8+5*ptrSize: filetabOffset (ptrSize bytes)
        // offset 8+6*ptrSize: pctabOffset (ptrSize bytes)
        // offset 8+7*ptrSize: pclnOffset (ptrSize bytes)

        int base = 8;
        long nfunc = readIntN(mem, pclnStart.add(base), ptrSize);
        long nfiles = readIntN(mem, pclnStart.add(base + ptrSize), ptrSize);
        long textStartOff = readIntN(mem, pclnStart.add(base + 2 * ptrSize), ptrSize);
        long funcnameOff = readIntN(mem, pclnStart.add(base + 3 * ptrSize), ptrSize);
        long cuOff = readIntN(mem, pclnStart.add(base + 4 * ptrSize), ptrSize);
        long filetabOff = readIntN(mem, pclnStart.add(base + 5 * ptrSize), ptrSize);
        long pctabOff = readIntN(mem, pclnStart.add(base + 6 * ptrSize), ptrSize);
        long pclnOff = readIntN(mem, pclnStart.add(base + 7 * ptrSize), ptrSize);

        out.println("nfunc=" + nfunc + " nfiles=" + nfiles);
        out.println("textStart=0x" + Long.toHexString(textStartOff));
        out.println("funcnameOffset=0x" + Long.toHexString(funcnameOff));
        out.println("cuOffset=0x" + Long.toHexString(cuOff));
        out.println("filetabOffset=0x" + Long.toHexString(filetabOff));
        out.println("pctabOffset=0x" + Long.toHexString(pctabOff));
        out.println("pclnOffset=0x" + Long.toHexString(pclnOff));

        // functab starts right after the header
        // In Go 1.18+, the functab offset is at the end of pcHeader
        // Actually, functab is at: 8 + 8*ptrSize (header size)
        // But in some versions it's stored separately. Let me compute:
        // The functab is typically at pclnOffset in Go 1.18+ format
        // Actually, Go's moduledataverify uses: md.ftab = ... which is the functab
        // functab is at headerSize + nfunc*ptrSize (the text->func mapping) + ...

        // Simpler approach: functab entries start right after the header
        // Actually in Go 1.18+ runtime, the functab is stored within pclntable
        // at a known offset. For Go 1.18 format (magic 0xfffffff1):
        // functab offset = 8 + 8*ptrSize
        long headerSize = 8 + 8 * ptrSize;
        long functabStart = headerSize;

        out.println("headerSize=" + headerSize + " functabStart=0x" + Long.toHexString(functabStart));

        // Determine actual text base address
        long textBase;
        MemoryBlock textBlock = null;
        for (MemoryBlock block : mem.getBlocks()) {
            if (block.getName().equals("__text")) {
                textBlock = block;
                break;
            }
        }
        if (textBlock != null) {
            textBase = textBlock.getStart().getOffset();
        } else {
            textBase = textStartOff;
        }
        out.println("textBase=0x" + Long.toHexString(textBase));

        // Each functab entry: { uint32 entryoff, uint32 funcoff }
        // entryoff: PC offset from textStart
        // funcoff: _func offset from pclntab start
        Map<Long, String> addrToName = new LinkedHashMap<>();
        int recovered = 0;
        int errors = 0;
        int maxRecover = (int)Math.min(nfunc, 200000);

        for (int i = 0; i < maxRecover; i++) {
            if (monitor.isCancelled()) break;
            try {
                Address entryAddr = pclnStart.add(functabStart + (long)i * 8);
                long entryOff = mem.getInt(entryAddr) & 0xFFFFFFFFL;
                long funcOff = mem.getInt(entryAddr.add(4)) & 0xFFFFFFFFL;

                long funcPC = textBase + entryOff;

                Address funcDataAddr = pclnStart.add(funcOff);
                long nameOff = mem.getInt(funcDataAddr.add(4)) & 0xFFFFFFFFL;

                Address nameAddr = pclnStart.add(funcnameOff + nameOff);
                StringBuilder sb = new StringBuilder();
                for (int j = 0; j < 512; j++) {
                    byte b = mem.getByte(nameAddr.add(j));
                    if (b == 0) break;
                    sb.append((char)(b & 0xFF));
                }
                String name = sb.toString();

                if (name.length() > 0 && name.length() < 500 && !name.contains("\u0000")) {
                    addrToName.put(funcPC, name);
                    recovered++;
                }
            } catch (Exception e) {
                errors++;
                if (errors > 1000 && recovered == 0) {
                    out.println("Too many errors with no recovery, aborting scan");
                    break;
                }
            }
        }

        out.println("\nRecovered " + recovered + " function names (errors: " + errors + ")\n");
        println("Recovered " + recovered + " names, errors=" + errors);

        // Print first 30 recovered names for diagnostics
        out.println("--- Sample recovered names ---");
        int sample = 0;
        for (Map.Entry<Long, String> entry : addrToName.entrySet()) {
            out.println("  0x" + Long.toHexString(entry.getKey()) + " -> " + entry.getValue());
            if (++sample >= 30) break;
        }
        out.println();

        // Apply names
        FunctionManager fm = currentProgram.getFunctionManager();
        int applied = 0;
        int notFound = 0;
        int tid = currentProgram.startTransaction("Rename Go functions");
        try {
            for (Map.Entry<Long, String> entry : addrToName.entrySet()) {
                Address addr = space.getAddress(entry.getKey());
                String name = entry.getValue();
                Function func = fm.getFunctionAt(addr);
                if (func != null) {
                    String safeName = name.replace("/", "_").replace("*", "ptr_")
                                          .replace("(", "_").replace(")", "_")
                                          .replace("[", "_").replace("]", "_")
                                          .replace("{", "_").replace("}", "_")
                                          .replace(" ", "_").replace(",", "_")
                                          .replace(";", "_").replace("<", "_")
                                          .replace(">", "_");
                    try {
                        func.setName(safeName, SourceType.ANALYSIS);
                        applied++;
                    } catch (Exception e) {
                        try {
                            func.setName(safeName + "__" + Long.toHexString(entry.getKey()), SourceType.ANALYSIS);
                            applied++;
                        } catch (Exception e2) {}
                    }
                } else {
                    notFound++;
                }
            }
        } finally {
            currentProgram.endTransaction(tid, true);
        }

        out.println("Applied " + applied + " names (not found: " + notFound + ")\n");
        println("Applied " + applied + " names, notFound=" + notFound);

        // Decompile targets
        out.println("\n=== DECOMPILATION ===\n");

        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        List<Function> targets = new ArrayList<>();
        FunctionIterator fiter = fm.getFunctions(true);
        while (fiter.hasNext()) {
            Function func = fiter.next();
            String fname = func.getName().toLowerCase();
            for (String t : DECOMPILE_TARGETS) {
                if (fname.contains(t)) {
                    targets.add(func);
                    break;
                }
            }
        }

        out.println("Found " + targets.size() + " target functions\n");
        println("Found " + targets.size() + " targets");

        for (Function func : targets) {
            out.println("  " + func.getName() + " @ " + func.getEntryPoint() +
                        " (" + func.getBody().getNumAddresses() + " bytes)");
        }
        out.println();

        int decompiled = 0;
        for (Function func : targets) {
            if (monitor.isCancelled()) break;
            long size = func.getBody().getNumAddresses();
            if (size > 200000) {
                out.println("SKIP (too large): " + func.getName() + " (" + size + " bytes)");
                continue;
            }
            out.println("============================================================");
            out.println("Function: " + func.getName());
            out.println("Address:  " + func.getEntryPoint());
            out.println("Size:     " + size + " bytes");
            out.println("============================================================");

            DecompileResults result = decomp.decompileFunction(func, 300, monitor);
            if (result.decompileCompleted()) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[FAILED: " + result.getErrorMessage() + "]");
            }
            out.println();
            decompiled++;
            if (decompiled % 5 == 0) println("Decompiled " + decompiled + "/" + targets.size());
        }

        out.println("\n=== DONE: " + decompiled + " functions decompiled ===");
        out.close();
        decomp.dispose();
        println("Done! " + decompiled + " decompiled -> " + OUTPUT);
    }
}
