//@category Analysis
//Dump disassembly around callsite to BuildCompletionsRequest

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound197DisasmGetCompCallsite extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round197_disasm_getcomp_callsite.txt";
    private static final long START = 0x10189b0d0L;
    private static final long END = 0x10189b150L;
    @Override
    public void run() throws Exception {
        Listing listing = currentProgram.getListing();
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionContaining(toAddr(START));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        Instruction inst = listing.getInstructionAt(toAddr(START));
        while (inst != null && inst.getAddress().getOffset() <= END) {
            out.println(inst.getAddress() + "\t" + inst);
            inst = inst.getNext();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
