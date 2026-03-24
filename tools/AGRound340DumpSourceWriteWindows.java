//@category Analysis
// Dump assembly windows around writes to +0x38 in functions referencing CortexStepMetadata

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

public class AGRound340DumpSourceWriteWindows extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round340_source_write_windows.txt";
    private static final long TYPE_ADDR = 0x108c26aa0L;

    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        Set<Function> funcs = new LinkedHashSet<>();

        ReferenceIterator rit = rm.getReferencesTo(toAddr(TYPE_ADDR));
        while (rit.hasNext()) {
            Reference ref = rit.next();
            Function f = fm.getFunctionContaining(ref.getFromAddress());
            if (f != null) funcs.add(f);
        }

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (Function f : funcs) {
                Instruction inst = listing.getInstructionAt(f.getEntryPoint());
                while (inst != null && f.getBody().contains(inst.getAddress())) {
                    String s = inst.toString().toLowerCase();
                    if (s.startsWith("str w") && s.contains("#0x38")) {
                        out.println("============================================================");
                        out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint());
                        out.println("TARGET_INST=" + inst.getAddress() + "\t" + inst.toString());
                        Instruction cur = inst;
                        for (int i = 0; i < 8 && cur != null; i++) cur = cur.getPrevious();
                        for (int i = 0; i < 20 && cur != null; i++) {
                            out.println(cur.getAddress() + "\t" + cur.toString());
                            cur = cur.getNext();
                        }
                        out.println();
                    }
                    inst = inst.getNext();
                }
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
