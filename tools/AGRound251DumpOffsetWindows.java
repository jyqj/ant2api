//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound251DumpOffsetWindows extends GhidraScript {
  static final long[] TARGETS={0x100af9f94L,0x100afa164L,0x100afa27cL,0x1013b3930L,0x1013b3cc8L};
  public void run() throws Exception {
    Listing l=currentProgram.getListing();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round251_offset_windows.txt"))){
      for(long t:TARGETS){
        out.println("=== 0x"+Long.toHexString(t)+" ===");
        Instruction inst=l.getInstructionAt(toAddr(t));
        if(inst==null) inst=l.getInstructionContaining(toAddr(t));
        Instruction cur=inst;
        for(int i=0;i<10 && cur!=null;i++) cur=cur.getPrevious();
        for(int i=0;i<22 && cur!=null;i++){
          out.println(cur.getAddress()+"\t"+cur.toString());
          cur=cur.getNext();
        }
        out.println();
      }
    }
    println("Wrote /tmp/ghidra_round251_offset_windows.txt");
  }
}
