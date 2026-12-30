import java.util.*;

class Solver {
    static double solve(int w, int h) {
        // Three bits per label, six per size and six for the largest area.
        Map<Long, Long> states = new HashMap<>();
        states.put(0L, 1L);
        int[] labels = new int[w], size = new int[9], rename = new int[9];
        for (int cell = 0; cell < w*h; ++cell) {
            int col = cell%w;
            Map<Long, Long> next = new HashMap<>();
            for (var entry : states.entrySet()) {
                long key = entry.getKey(), count = entry.getValue();
                int best = (int)(key & 63);
                long data = key >> 6;
                for (int i = 0; i < w; ++i) {
                    labels[i] = (int)(data & 7);
                    data >>= 3;
                }
                for (int i = 1; i <= 5; ++i) {
                    size[i] = (int)(data & 63);
                    data >>= 6;
                }
                int up = labels[col], left = col == 0 ? 0 : labels[col-1];
                // On the last row the previous cell has no future neighbor.
                if (cell >= w*(h-1) && col > 0) labels[col-1] = 0;
                for (int black = 0; black <= 1; ++black) {
                    labels[col] = 0;
                    if (black != 0) {
                        int a = up != 0 ? up : (left != 0 ? left : 8);
                        if (a == 8) size[a] = 0;
                        if (left != 0 && up != 0 && left != up) {
                            size[a] += size[left];
                            for (int i = 0; i < w; ++i)
                                if (labels[i] == left) labels[i] = a;
                        }
                        labels[col] = a;
                        best = Math.max(best, ++size[a]);
                    }

                    if (cell+1 == w*h) labels[col] = 0;
                    // Canonicalize component IDs before merging equal states.
                    Arrays.fill(rename, 0);
                    int used = 0;
                    long code = best;
                    for (int i = 0; i < w; ++i) {
                        int a = labels[i];
                        if (a != 0 && rename[a] == 0) {
                            code |= (long)size[a] << (6+3*w+6*used);
                            rename[a] = ++used;
                        }
                        code |= (long)rename[a] << (6+3*i);
                    }
                    next.merge(code, count, Long::sum);
                }
            }
            states = next;
        }
        long total = 0;
        for (var entry : states.entrySet())
            total += (entry.getKey() & 63)*entry.getValue();
        return (double)total/(1L << (w*h));
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(7, 7));
    }
}
