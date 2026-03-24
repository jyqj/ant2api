//@category Analysis
//Decompile HandleStreamingCommandRequest.Reset to recover runtime type addr

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound214HandleStreamingCommandReset extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round214_handle_reset.txt";
    private static final long TARGET = 0x10097c3e0L;
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        if (f != null) {
            DecompInterface decomp = new DecompInterface();
            decomp.openProgram(currentProgram);
            DecompileResults res = decomp.decompileFunction(f, 120, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
            }
            decomp.dispose();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
