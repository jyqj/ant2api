//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound226Decompile3EC380 extends GhidraScript {
  public void run() throws Exception {
    Function f=currentProgram.getFunctionManager().getFunctionAt(toAddr(0x1013ec380L));
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round226_3ec380.txt"))){
      out.println("FUNCTION="+(f==null?"<none>":f.getName(true)));
      if(f!=null){
        DecompInterface d=new DecompInterface();
        d.openProgram(currentProgram);
        DecompileResults r=d.decompileFunction(f,120,monitor);
        if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
        else out.println("[DECOMPILATION FAILED] "+r.getErrorMessage());
        d.dispose();
      }
    }
    println("Wrote /tmp/ghidra_round226_3ec380.txt");
  }
}
