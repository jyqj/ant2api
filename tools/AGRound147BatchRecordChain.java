//@category Analysis
//Trace RecordChatRequestRecordRequest / BatchRecordChatRequestRecordsRequest allocation chain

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

public class AGRound147BatchRecordChain extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round147_batch_record_chain.txt";
    private static final long[] RESET_FUNCS = {
        0x10090dcd0L, // RecordChatRequestRecordRequest.Reset
        0x10090dfc0L  // BatchRecordChatRequestRecordsRequest.Reset
    };
    private static final long[] EXTRA_TARGETS = {
        0x10090dec0L, // RecordChatRequestRecordRequest.GetChatRequest
        0x10090e180L, // BatchRecordChatRequestRecordsRequest.GetChatRecords
        0x101541b00L  // apiServerServiceClient.BatchRecordChatRequestRecords
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        ReferenceManager refman = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));

        Map<Long, Long> typeByReset = new LinkedHashMap<>();
        out.println("=== RESOLVE TYPE ADDRS FROM RESET FUNCTIONS ===");
        for (long resetAddr : RESET_FUNCS) {
            Function func = fm.getFunctionAt(toAddr(resetAddr));
            out.println("------------------------------------------------------------");
            out.println("RESET=0x" + Long.toHexString(resetAddr));
            out.println("FUNCTION=" + (func == null ? "<none>" : func.getName(true)));
            if (func == null) continue;
            Long page = null;
            int count = 0;
            for (Instruction ins = listing.getInstructionAt(func.getEntryPoint()); ins != null && count < 20; ins = ins.getNext()) {
                String txt = ins.toString();
                out.println(ins.getAddress() + " :: " + txt);
                if (txt.startsWith("adrp x0,0x")) {
                    try { page = Long.parseLong(txt.substring("adrp x0,0x".length()), 16); } catch (Exception e) {}
                }
                if (page != null && txt.startsWith("add x0,x0,#0x")) {
                    try {
                        long imm = Long.parseLong(txt.substring("add x0,x0,#0x".length()), 16);
                        long typeAddr = page + imm;
                        typeByReset.put(resetAddr, typeAddr);
                        out.println("TYPE_ADDR=0x" + Long.toHexString(typeAddr));
                    } catch (Exception e) {}
                }
                count++;
            }
            out.println();
        }

        Set<Function> callers = new LinkedHashSet<>();
        out.println("=== REFERENCES TO TYPE ADDRS ===");
        for (Map.Entry<Long, Long> entry : typeByReset.entrySet()) {
            long resetAddr = entry.getKey();
            long typeAddr = entry.getValue();
            out.println("------------------------------------------------------------");
            out.println("RESET=0x" + Long.toHexString(resetAddr));
            out.println("TYPE_ADDR=0x" + Long.toHexString(typeAddr));
            ReferenceIterator refs = refman.getReferencesTo(toAddr(typeAddr));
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

        out.println("=== EXTRA TARGET XREFS ===");
        for (long target : EXTRA_TARGETS) {
            out.println("------------------------------------------------------------");
            Function func = fm.getFunctionAt(toAddr(target));
            out.println("TARGET=0x" + Long.toHexString(target));
            out.println("FUNCTION=" + (func == null ? "<none>" : func.getName(true)));
            ReferenceIterator refs = refman.getReferencesTo(toAddr(target));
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

        out.println("=== DECOMPILE CALLERS ===");
        for (Function func : callers) {
            if (monitor.isCancelled()) break;
            long size = func.getBody().getNumAddresses();
            out.println("------------------------------------------------------------");
            out.println("CALLER=" + func.getName(true));
            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + size);
            if (size > 40000) {
                out.println("[SKIPPED: TOO LARGE]");
                out.println();
                continue;
            }
            DecompileResults result = decomp.decompileFunction(func, 240, monitor);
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
