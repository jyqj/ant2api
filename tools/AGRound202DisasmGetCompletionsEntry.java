//@category Analysis
//Dump entry disassembly of getCompletionsForCommandOrTab

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound202DisasmGetCompletionsEntry extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round202_getcomp_entry.txt";
    private static final long TARGET = 0x10189a250L;
    @Override
    public void run() throws Exception {
        Listing listing = currentProgram.getListing();
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        if (f != null) {
            Instruction inst = listing.getInstructionAt(f.getEntryPoint());
            int count = 0;
            while (inst != null && f.getBody().contains(inst.getAddress()) && count < 220) {
                out.println(inst.getAddress() + "\t" + inst);
                inst = inst.getNext();
                count++;
            }
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
