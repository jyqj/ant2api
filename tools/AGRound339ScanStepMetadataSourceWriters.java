//@category Analysis
// Find functions referencing CortexStepMetadata type and dump writes to +0x38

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
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound339ScanStepMetadataSourceWriters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round339_stepmeta_source_writers.txt";
    private static final long TYPE_ADDR = 0x108c26aa0L;

    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Set<Function> funcs = new LinkedHashSet<>();

        ReferenceIterator it = rm.getReferencesTo(toAddr(TYPE_ADDR));
        while (it.hasNext()) {
            Reference ref = it.next();
            Function f = fm.getFunctionContaining(ref.getFromAddress());
            if (f != null) funcs.add(f);
        }

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (Function f : funcs) {
                boolean header = false;
                Instruction inst = listing.getInstructionAt(f.getEntryPoint());
                while (inst != null && f.getBody().contains(inst.getAddress())) {
                    String s = inst.toString().toLowerCase();
                    boolean off = s.contains("#0x38");
                    boolean write = s.startsWith("str ") || s.startsWith("strb ") || s.startsWith("stur ");
                    if (off && write) {
                        if (!header) {
                            out.println("============================================================");
                            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint());
                            out.println("SIZE=" + f.getBody().getNumAddresses());
                            header = true;
                        }
                        out.println(inst.getAddress() + "\t" + inst.toString());
                    }
                    inst = inst.getNext();
                }
                if (header && f.getBody().getNumAddresses() <= 2200) {
                    out.println("--- DECOMPILE ---");
                    DecompileResults res = decomp.decompileFunction(f, 90, monitor);
                    if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                        out.println(res.getDecompiledFunction().getC());
                    } else {
                        out.println("[DECOMPILATION FAILED]");
                    }
                }
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
