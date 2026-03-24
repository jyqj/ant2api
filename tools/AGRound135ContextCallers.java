//@category Analysis
//Find callers for context-module constructors and decompile caller bodies

import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

public class AGRound135ContextCallers extends GhidraScript {

    private static final String OUTPUT_FILE = "/tmp/ghidra_round135_context_callers.txt";

    private static final long[] TARGETS = {
        0x10151b420L, // NewContextModule
        0x10151b250L  // NewContextModuleFromWorkspace
    };

    private String symbolsAt(SymbolTable symtab, Address addr) {
        StringBuilder sb = new StringBuilder();
        SymbolIterator it = symtab.getSymbolsAsIterator(addr);
        boolean first = true;
        while (it.hasNext()) {
            Symbol sym = it.next();
            if (!first) sb.append(", ");
            sb.append(sym.getName(true));
            first = false;
        }
        if (sb.length() == 0) return "<no-symbol>";
        return sb.toString();
    }

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager refman = currentProgram.getReferenceManager();
        SymbolTable symtab = currentProgram.getSymbolTable();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long target : TARGETS) {
            Address addr = toAddr(target);
            out.println("===== TARGET 0x" + Long.toHexString(target) + " =====");
            out.println("symbol: " + symbolsAt(symtab, addr));
            var refs = refman.getReferencesTo(addr);
            List<Reference> refList = new ArrayList<>();
            while (refs.hasNext()) {
                refList.add(refs.next());
            }
            out.println("ref_count: " + refList.size());
            List<Function> callers = new ArrayList<>();
            Set<String> seen = new HashSet<>();
            for (Reference ref : refList) {
                Address from = ref.getFromAddress();
                Function func = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println("REF " + from + " :: " + ref.getReferenceType() + " :: " + (func == null ? "<no-func>" : func.getName(true)) + " :: " + (ins == null ? "<no-ins>" : ins.toString()));
                if (func != null && !func.getEntryPoint().equals(addr)) {
                    String key = func.getEntryPoint().toString();
                    if (!seen.contains(key)) {
                        seen.add(key);
                        callers.add(func);
                    }
                }
            }
            for (Function func : callers) {
                long size = func.getBody().getNumAddresses();
                out.println();
                out.println("--- CALLER " + func.getName(true) + " @ " + func.getEntryPoint() + " size=" + size + " ---");
                if (size > 10000) {
                    out.println("[SKIP LARGE FUNCTION]");
                    continue;
                }
                DecompileResults result = decomp.decompileFunction(func, 120, monitor);
                if (result.decompileCompleted() && result.getDecompiledFunction() != null) {
                    out.println(result.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
            }
            out.println();
        }
        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
