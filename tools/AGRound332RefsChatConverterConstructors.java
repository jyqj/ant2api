//@category Analysis
// List refs to key chat converter constructors and dispatch map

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
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound332RefsChatConverterConstructors extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round332_converter_refs.txt";
    private static final long[] TARGETS = {
        0x1012e8730L, // NewEphemeralMessageStringConverter
        0x1012e8750L, // NewConversationHistoryStringConverter
        0x1012e8770L, // NewKnowledgeArtifactsStringConverter
        0x1012e87b0L, // NewSystemMessageStringConverter
        0x108227ee0L  // dispatch map used by StepToJudgeString
    };

    @Override
    public void run() throws Exception {
        ReferenceManager refman = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        SymbolTable symtab = currentProgram.getSymbolTable();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        Set<Function> funcs = new LinkedHashSet<>();

        for (long target : TARGETS) {
            Address addr = toAddr(target);
            Symbol sym = symtab.getPrimarySymbol(addr);
            out.println("============================================================");
            out.println(String.format("TARGET=0x%x ADDR=%s SYMBOL=%s", target, addr,
                sym == null ? "<none>" : sym.getName(true)));
            ReferenceIterator refs = refman.getReferencesTo(addr);
            int count = 0;
            while (refs.hasNext()) {
                Reference ref = refs.next();
                count++;
                Address from = ref.getFromAddress();
                Function func = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println("REF " + from + " :: " + ref.getReferenceType() + " :: " +
                    (func == null ? "<no-func>" : func.getName(true)) + " :: " +
                    (ins == null ? "<no-ins>" : ins));
                if (func != null) funcs.add(func);
            }
            out.println("ref_count=" + count);
            out.println();
        }

        out.println("=== DECOMPILE SMALL CALLERS ===");
        for (Function func : funcs) {
            long size = func.getBody().getNumAddresses();
            if (size > 900) continue;
            out.println("------------------------------------------------------------");
            out.println("FUNCTION=" + func.getName(true));
            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + size);
            DecompileResults res = decomp.decompileFunction(func, 90, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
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
