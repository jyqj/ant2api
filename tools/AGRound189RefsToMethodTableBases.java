//@category Analysis
//List refs to ApiServerClient(V2) method table bases

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound189RefsToMethodTableBases extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round189_table_base_refs.txt";
    private static final long[] TARGETS = {0x107a41330L, 0x107a41480L};
    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long t : TARGETS) {
            Address a = toAddr(t);
            out.println("============================================================");
            out.println("BASE=" + a);
            for (Reference ref : rm.getReferencesTo(a)) {
                Function caller = fm.getFunctionContaining(ref.getFromAddress());
                out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" + (caller == null ? "<none>" : caller.getName(true)));
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
