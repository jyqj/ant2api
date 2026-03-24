//@category Analysis
//Dump disassembly of ApiServerClient_.GetStreamingExternalChatCompletions

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound175DisasmApiServerBYOM extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round175_disasm_apiserver_byom.txt";
    private static final long TARGET = 0x101844280L;
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        out.println("ENTRY=0x" + Long.toHexString(TARGET));
        if (f != null) {
            Instruction inst = listing.getInstructionAt(f.getEntryPoint());
            int count = 0;
            while (inst != null && f.getBody().contains(inst.getAddress()) && count < 240) {
                out.println(inst.getAddress() + "\t" + inst);
                inst = inst.getNext();
                count++;
            }
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
