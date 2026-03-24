//@category Analysis
//Decompile Server.HandleStreamingCommand

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound216ServerHandleStreamingCommand extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round216_server_handle_streaming_command.txt";
    private static final long TARGET = 0x1019852d0L;
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        if (f != null) {
            out.println("SIZE=" + f.getBody().getNumAddresses());
            DecompInterface decomp = new DecompInterface();
            decomp.openProgram(currentProgram);
            DecompileResults res = decomp.decompileFunction(f, 300, monitor);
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
