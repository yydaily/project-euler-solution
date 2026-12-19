import java.nio.file.Files;
import java.nio.file.Path;
import java.util.*;

class Solver {
    public static void main(String[] args) throws Exception {
        int n = 500;
        int[][] edges = new int[n+1][2];
        for (int c = 0; c < 2; ++c) {
            Path path = Path.of(c == 0 ? "0673_beds.txt" : "0673_desks.txt");
            for (String line : Files.readAllLines(path)) {
                String[] pair = line.split(",");
                int x = Integer.parseInt(pair[0]), y = Integer.parseInt(pair[1]);
                edges[x][c] = y;
                edges[y][c] = x;
            }
        }
        Map<List<Integer>, Integer> copies = new HashMap<>();
        boolean[] seen = new boolean[n+1];
        long ans = 1;
        for (int s = 1; s <= n; ++s) {
            if (seen[s]) continue;
            Deque<Integer> stack = new ArrayDeque<>();
            stack.push(s);
            int size = 0;
            int[] degree = new int[2];
            while (!stack.isEmpty()) {
                int x = stack.pop();
                if (seen[x]) continue;
                seen[x] = true;
                ++size;
                for (int c = 0; c < 2; ++c) {
                    if (edges[x][c] == 0) continue;
                    ++degree[c];
                    stack.push(edges[x][c]);
                }
            }
            int count = copies.merge(List.of(size, degree[0], degree[1]), 1, Integer::sum);
            int ways = degree[0]+degree[1] == 2*size ? size : 2-size%2;
            ans = ans * count * ways % 999999937;
        }
        System.out.println(ans);
    }
}
