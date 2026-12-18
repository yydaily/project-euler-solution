import java.util.*;

class Solver {
    static final long MOD = 10000000000L;

    // Balanced parentheses enumerate noncrossing matchings in cyclic order.
    static List<int[]> matchings(int degree) {
        List<int[]> result = new ArrayList<>();
        for (int mask = 0; mask < (1 << degree); ++mask) {
            int[] stack = new int[degree], pairs = new int[degree];
            int top = 0, used = 0;
            for (int i = 0; i < degree; ++i) {
                if (((mask >> i) & 1) != 0) {
                    stack[top++] = i;
                } else {
                    if (top == 0)
                        break;
                    pairs[used++] = stack[--top];
                    pairs[used++] = i;
                }
            }
            if (used == degree)
                result.add(pairs);
        }
        return result;
    }

    static Map<String, Long> advanceVertex(Map<String, Long> dp, int pos, int incoming, int outgoing) {
        int size = dp.keySet().iterator().next().length();
        int[] local = new int[incoming + outgoing];
        int[] keep = new int[size - incoming + outgoing], rank = new int[size + outgoing];
        int used = 0;
        for (int i = 0; i < incoming; ++i)
            local[i] = pos + i;
        for (int i = 0; i < outgoing; ++i)
            local[incoming + i] = size + outgoing + i;

        // Replace the incoming ends by new frontier ends in reverse cyclic order.
        for (int i = 0; i < pos; ++i)
            keep[used++] = i;
        for (int i = 0; i < outgoing; ++i)
            keep[used++] = size + i;
        for (int i = pos + incoming; i < size; ++i)
            keep[used++] = i;
        for (int i = 0; i < keep.length; ++i)
            rank[keep[i]] = i;

        Map<String, Long> next = new HashMap<>();
        List<int[]> options = matchings(incoming + outgoing);
        for (Map.Entry<String, Long> entry : dp.entrySet()) {
            String state = entry.getKey();
            long ways = entry.getValue();
            int[] initial = new int[size + 2 * outgoing];
            for (int i = 0; i < size; ++i)
                initial[i] = state.charAt(i);
            for (int i = 2 * outgoing - 1; i >= 0; --i)
                initial[size + 2 * outgoing - 1 - i] = size + i;

            for (int[] pairs : options) {
                int[] mate = initial.clone();
                boolean valid = true;
                for (int i = 0; i < pairs.length; i += 2) {
                    int a = local[pairs[i]], b = local[pairs[i + 1]];
                    int x = mate[a], y = mate[b];
                    if (x == b && (keep.length > 0 || i + 2 < pairs.length)) {
                        valid = false;  // Premature cycle.
                        break;
                    }
                    mate[x] = y;
                    mate[y] = x;
                }
                if (valid) {
                    StringBuilder builder = new StringBuilder();
                    for (int v : keep)
                        builder.append((char) rank[mate[v]]);
                    String key = builder.toString();
                    next.put(key, (next.getOrDefault(key, 0L) + ways) % MOD);
                }
            }
        }
        return next;
    }

    static long paths(int width, int height) {
        Map<String, Long> dp = new HashMap<>();
        dp.put("", 1L);
        for (int row = 0; row <= height; ++row) {
            int pos = 0;
            for (int col = 0; col <= width; ++col) {
                int vertical = (col == 0 || col == width) ? 1 : 2;
                int horizontal = (row == 0 || row == height) ? 1 : 2;
                int incoming = (row > 0 ? vertical : 0) + (col > 0 ? horizontal : 0);
                int down = row < height ? vertical : 0;
                int outgoing = down + (col < width ? horizontal : 0);
                dp = advanceVertex(dp, pos, incoming, outgoing);
                pos += down;
            }
        }
        return dp.get("");
    }

    public static void main(String[] args) {
        System.out.println(paths(6, 10));
    }
}
