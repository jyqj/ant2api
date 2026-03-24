//@category Analysis
//List refs to HandleStreamingCommandRequest runtime type addr

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound215RefsTypeHandleReq extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round215_refs_type_handle_req.txt";
    private static final long TARGET = 0x108beab20L;
    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Address a = toAddr(TARGET);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("TARGET=" + a);
        for (Reference ref : rm.getReferencesTo(a)) {
            Function caller = fm.getFunctionContaining(ref.getFromAddress());
            out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" + (caller == null ? "<none>" : caller.getName(true)));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
