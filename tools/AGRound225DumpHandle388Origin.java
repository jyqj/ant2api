//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound225DumpHandle388Origin extends GhidraScript {
  public void run() throws Exception {
    Listing l=currentProgram.getListing();
    long start=0x101898120L, end=0x101898220L;
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round225_handle_388_origin.txt"))){
      Instruction inst=l.getInstructionAt(toAddr(start));
      while(inst!=null && inst.getAddress().getOffset()<=end){
        out.println(inst.getAddress()+"\t"+inst.toString());
        inst=inst.getNext();
      }
    }
    println("Wrote /tmp/ghidra_round225_handle_388_origin.txt");
  }
}
