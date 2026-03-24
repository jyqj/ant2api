//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound228DecompileHandleCalls extends GhidraScript {
  static final long[] ADDRS={0x10189c190L,0x10189f530L,0x10189f0c0L,0x10151a950L};
  public void run() throws Exception {
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round228_handle_calls.txt"))){
      for(long a:ADDRS){
        Function f=fm.getFunctionAt(toAddr(a));
        out.println("=== 0x"+Long.toHexString(a)+" "+(f==null?"<none>":f.getName(true))+" ===");
        if(f!=null){
          DecompileResults r=d.decompileFunction(f,120,monitor);
          if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
          else out.println("[DECOMPILATION FAILED] "+r.getErrorMessage());
        }
        out.println();
      }
    }
    d.dispose();
    println("Wrote /tmp/ghidra_round228_handle_calls.txt");
  }
}
