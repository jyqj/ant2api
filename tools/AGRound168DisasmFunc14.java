//@category Analysis
//Dump disassembly of GetStreamingExternalChatCompletions.func1.4

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound168DisasmFunc14 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round168_disasm_func14.txt";
    private static final long TARGET = 0x1014eaf30L;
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
            while (inst != null && f.getBody().contains(inst.getAddress())) {
                out.println(inst.getAddress() + "\t" + inst);
                inst = inst.getNext();
            }
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
