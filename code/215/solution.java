import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final int WIDTH = 32;
    static final Map<Integer, Integer> ids = new HashMap<>();
    static final List<int[]> pairs = new ArrayList<>();

    static int rowId(int mask) {
        return ids.computeIfAbsent(mask, key -> ids.size());
    }

    static void extend(int x, int y, int a, int b) {
        if (x == y) {
            if (x == WIDTH) pairs.add(new int[]{rowId(a), rowId(b)});
            return;
        }
        // Only the other endpoint can cause a new crack.
        for (int length = 2; length <= 3; length++) {
            int end = Math.min(x, y) + length;
            if (end > WIDTH) continue;
            int seam = end == WIDTH ? 0 : 1 << end;
            if (x < y) extend(end, y, a | seam, b);
            else extend(x, end, a, b | seam);
        }
    }

    public static void main(String[] args) {
        // The first bricks must differ. Generate each unordered pair once.
        extend(2, 3, 1 << 2, 1 << 3);
        long[] ways = new long[ids.size()];
        Arrays.fill(ways, 1);
        for (int height = 2; height <= 5; height++) {
            long[] next = new long[ids.size()];
            for (int[] pair : pairs) {
                int a = pair[0], b = pair[1];
                next[a] += ways[b];
                next[b] += ways[a];
            }
            ways = next;
        }

        // Join two five-row walls across their middle seam in either order.
        long total = 0;
        for (int[] pair : pairs) total += 2 * ways[pair[0]] * ways[pair[1]];
        System.out.println(total);
    }
}
