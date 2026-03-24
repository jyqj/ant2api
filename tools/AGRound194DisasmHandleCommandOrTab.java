//@category Analysis
//Dump partial disassembly around CompletionProvider.HandleCommandOrTab slot calls

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound194DisasmHandleCommandOrTab extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round194_disasm_handle_command_or_tab.txt";
    private static final long START = 0x101898e60L;
    private static final long END = 0x101898ef0L;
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
