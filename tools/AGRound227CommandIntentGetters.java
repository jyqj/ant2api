//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound227CommandIntentGetters extends GhidraScript {
  static final long[] ADDRS={
    0x100901270L,0x100901290L,0x1009012b0L,0x1009012d0L,0x1009012f0L,0x100901390L,0x1009013b0L
  };
  public void run() throws Exception {
    FunctionManager fm=currentProgram.getFunctionManager();
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round227_command_intent_getters.txt"))){
      for(long a:ADDRS){
        Function f=fm.getFunctionAt(toAddr(a));
        if(f==null) continue;
        out.println("=== 0x"+Long.toHexString(a)+" "+f.getName(true)+" ===");
        DecompileResults r=d.decompileFunction(f,60,monitor);
        if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
        else out.println("[DECOMPILATION FAILED] "+r.getErrorMessage());
        out.println();
      }
    }
    d.dispose();
    println("Wrote /tmp/ghidra_round227_command_intent_getters.txt");
  }
}
