//@category Analysis
//List direct callers of ApiServerClient_.GetStreamingExternalChatCompletions

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound182CallersOfApiServerBYOM extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round182_callers_apiserver_byom.txt";
    private static final long TARGET = 0x101844280L;
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager rm = currentProgram.getReferenceManager();
        Address addr = toAddr(TARGET);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("TARGET=" + addr);
        for (Reference ref : rm.getReferencesTo(addr)) {
            Function caller = fm.getFunctionContaining(ref.getFromAddress());
            out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" + (caller == null ? "<none>" : caller.getName(true)));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
