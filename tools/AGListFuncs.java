//List all functions to understand naming conventions
//@category Analysis

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGListFuncs extends GhidraScript {
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        PrintWriter out = new PrintWriter(new FileWriter("/tmp/ghidra_all_functions.txt"));

        int total = 0;
        int named = 0;
        FunctionIterator iter = fm.getFunctions(true);
        while (iter.hasNext() && !monitor.isCancelled()) {
            Function func = iter.next();
            String name = func.getName(true);
            long size = func.getBody().getNumAddresses();
            out.println(name + "\t" + func.getEntryPoint() + "\t" + size);
            total++;
            if (!name.startsWith("FUN_")) named++;
        }
        out.close();

        println("Total functions: " + total);
        println("Named functions: " + named);
        println("Output: /tmp/ghidra_all_functions.txt");
    }
}
