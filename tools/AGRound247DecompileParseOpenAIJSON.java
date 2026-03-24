//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound247DecompileParseOpenAIJSON extends GhidraScript {
  public void run() throws Exception {
    long a=0x1013b3860L;
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    Function f=currentProgram.getFunctionManager().getFunctionAt(toAddr(a));
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round247_parse_openai_json.txt"))){
      out.println("FUNCTION="+(f==null?"<none>":f.getName(true)));
      if(f!=null){
        DecompileResults r=d.decompileFunction(f,120,monitor);
        if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
        else out.println("[DECOMPILATION FAILED] "+r.getErrorMessage());
      }
    }
    d.dispose();
    println("Wrote /tmp/ghidra_round247_parse_openai_json.txt");
  }
}
