import java.util.ArrayList;
class Solver {
    static ArrayList<ArrayList<Integer>> graph = new ArrayList<>();

    static void linkEdge(int u, int v) {
        graph.get(u).add(v);
        graph.get(v).add(u);
    }

    static long solve(int half) {
        graph.clear();
        for (int i = 0; i < 8; ++i) graph.add(new ArrayList<>());
        for (int i = 1; i <= 7; ++i) linkEdge(0,i);
        int first = 1;
        for (int depth = 1; depth < half; ++depth) {
            int end = graph.size();
            for (int i = first; i < end; ++i)
                linkEdge(i, i+1 == end ? first : i+1);
            for (int i = first; i < end; ++i) {
                int next = i+1 == end ? first : i+1;
                // Account for the two shared children, including the wraparound.
                int parents = graph.get(i).size()-2-(i == first ? 0 : 1);
                for (int j = 0; j < 3-parents; ++j) {
                    int id = graph.size();
                    graph.add(new ArrayList<>());
                    linkEdge(i,id);
                }
                int id = graph.size();
                graph.add(new ArrayList<>());
                linkEdge(i,id);
                linkEdge(next,id);
            }
            first = end;
        }
        int size = graph.size();
        long[] ways = new long[size];
        ways[0] = 1;
        for (int step = 0; step < half; ++step) {
            long[] next = new long[size];
            for (int i = 0; i < size; ++i)
                if (ways[i] != 0)
                    for (int v : graph.get(i)) next[v] += ways[i];
            ways = next;
        }
        long total = 0;
        for (long value : ways) total += value*value;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10));
    }
}
