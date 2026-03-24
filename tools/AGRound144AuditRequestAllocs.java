//@category Analysis
//Find request type addrs and their alloc/caller sites for context audit RPCs

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.Map;
import java.util.Set;

public class AGRound144AuditRequestAllocs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round144_audit_request_allocs.txt";

    private static final long[] RESET_FUNCS = {
        0x100911010L, // RecordContextRefreshRequest.Reset
        0x100911970L, // RecordPinnedContextRequest.Reset
        0x1009051a0L, // analytics.RecordContextToPromptRequest.Reset? may be absent
        0x1008f3c10L  // fallback candidate for analytics request reset (if present)
    };

    private static final long[] TARGET_TYPE_ADDRS = {
        0x1088ea860L // already-known persistent state for contrast
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        ReferenceManager refman = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));

        Map<Long, Long> discoveredTypes = new LinkedHashMap<>();
        out.println("=== RESET FUNCTION HEAD INSTRUCTIONS ===");
        for (long addrLong : RESET_FUNCS) {
            Address addr = toAddr(addrLong);
            Function func = fm.getFunctionAt(addr);
            out.println("------------------------------------------------------------");
            out.println("RESET_ADDR=0x" + Long.toHexString(addrLong));
            out.println("FUNCTION=" + (func == null ? "<none>" : func.getName(true)));
            if (func == null) continue;
            int count = 0;
            for (Instruction ins = listing.getInstructionAt(func.getEntryPoint()); ins != null && count < 16; ins = ins.getNext()) {
                out.println(ins.getAddress() + " :: " + ins);
                String txt = ins.toString();
                if (txt.startsWith("add x0,x0,#0x")) {
                    try {
                        String hex = txt.substring(txt.indexOf("#0x") + 3);
                        long imm = Long.parseLong(hex, 16);
                        long page = func.getEntryPoint().getOffset() & ~0xfffL;
                        long typeAddr = page + imm;
                        discoveredTypes.put(addrLong, typeAddr);
                        out.println("DISCOVERED_TYPE_ADDR=0x" + Long.toHexString(typeAddr));
                    } catch (Exception e) {
                    }
                }
                count++;
            }
            DecompileResults result = decomp.decompileFunction(func, 120, monitor);
            if (result.decompileCompleted() && result.getDecompiledFunction() != null) {
                out.println(result.getDecompiledFunction().getC());
            }
            out.println();
        }

        Set<Function> callers = new LinkedHashSet<>();
        out.println("=== TYPE ADDR REFERENCES ===");
        for (Map.Entry<Long, Long> e : discoveredTypes.entrySet()) {
            long resetAddr = e.getKey();
            long typeAddr = e.getValue();
            Address addr = toAddr(typeAddr);
            out.println("------------------------------------------------------------");
            out.println("FROM_RESET=0x" + Long.toHexString(resetAddr));
            out.println("TYPE_ADDR=0x" + Long.toHexString(typeAddr));
            ReferenceIterator refs = refman.getReferencesTo(addr);
            int count = 0;
            while (refs.hasNext()) {
                Reference ref = refs.next();
                count++;
                Address from = ref.getFromAddress();
                Function caller = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println(from + " :: " + ref.getReferenceType() + " :: " +
                    (caller == null ? "<no-func>" : caller.getName(true)) + " :: " +
                    (ins == null ? "<no-ins>" : ins.toString()));
                if (caller != null) callers.add(caller);
            }
            out.println("ref_count=" + count);
            out.println();
        }

        out.println("=== DECOMPILE CALLERS OF TYPE ADDRS ===");
        for (Function func : callers) {
            if (monitor.isCancelled()) break;
            long size = func.getBody().getNumAddresses();
            out.println("------------------------------------------------------------");
            out.println("CALLER=" + func.getName(true));
            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + size);
            if (size > 25000) {
                out.println("[SKIPPED: TOO LARGE]");
                out.println();
                continue;
            }
            DecompileResults result = decomp.decompileFunction(func, 180, monitor);
            if (result.decompileCompleted() && result.getDecompiledFunction() != null) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
        }

        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
