import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

class Solver {
    static int maximumSaving(List<int[]> graph) {
        int n = graph.size(), saving = 0;
        for (int i = 0; i < n; i++)
            for (int j = 0; j < i; j++)
                saving += graph.get(i)[j];

        // Prim's algorithm: cost[v] is the cheapest edge from the tree to v.
        int[] cost = new int[n];
        Arrays.fill(cost, Integer.MAX_VALUE);
        boolean[] used = new boolean[n];
        cost[0] = 0;
        for (int step = 0; step < n; step++) {
            int u = -1;
            for (int v = 0; v < n; v++)
                if (!used[v] && (u < 0 || cost[v] < cost[u]))
                    u = v;
            if (cost[u] == Integer.MAX_VALUE)
                throw new IllegalArgumentException("Disconnected network");
            used[u] = true;
            saving -= cost[u];
            int[] row = graph.get(u);
            for (int v = 0; v < n; v++)
                if (!used[v] && row[v] > 0)
                    cost[v] = Math.min(cost[v], row[v]);
        }
        return saving;
    }

    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/107/in");
        List<int[]> graph = new ArrayList<>();
        for (String line : Files.readAllLines(input)) {
            String[] fields = line.replace('-', '0').trim().split("[,\\s]+");
            if (fields.length > 1) // Skip the optional size header.
                graph.add(Arrays.stream(fields).mapToInt(Integer::parseInt).toArray());
        }
        System.out.println(maximumSaving(graph));
    }
}
