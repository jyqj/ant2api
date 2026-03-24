//@category Analysis
//Scan HandleCommandOrTab disassembly for stack slot 0xb8

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound217ScanHandleB8 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round217_handle_b8.txt";
    private static final long TARGET = 0x1018973a0L;
    @Override
    public void run() throws Exception {
        Listing listing = currentProgram.getListing();
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        if (f != null) {
            Instruction inst = listing.getInstructionAt(f.getEntryPoint());
            while (inst != null && f.getBody().contains(inst.getAddress())) {
                String s = inst.toString();
                if (s.contains("#0xb8") || s.contains("#0xB8")) {
                    out.println(inst.getAddress() + "\t" + s);
                }
                inst = inst.getNext();
            }
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
