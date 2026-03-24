//@category Analysis
//Dump disassembly around HandleCommandOrTab -> getCompletionsForCommandOrTab callsite

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound204DisasmHandleCommandCallsite extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round204_handle_callsite.txt";
    private static final long START = 0x1018988b0L;
    private static final long END = 0x101898930L;
    @Override
    public void run() throws Exception {
        Listing listing = currentProgram.getListing();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        Instruction inst = listing.getInstructionAt(toAddr(START));
        while (inst != null && inst.getAddress().getOffset() <= END) {
            out.println(inst.getAddress() + "\t" + inst);
            inst = inst.getNext();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
