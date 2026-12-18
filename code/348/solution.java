import java.util.*;

class Solver {
    static long solve(int wanted) {
        final int MOD = 16 * 9 * 7;
        boolean[] square = new boolean[MOD];
        List<List<Integer>> buckets = new ArrayList<>();
        for (int i = 0; i < MOD; ++i) buckets.add(new ArrayList<>());
        for (int i = 0; i < MOD; ++i) square[i * i % MOD] = true;

        int b = 2, start = 1;
        long total = 0, bound = 10;
        for (int digits = 1; ; ++digits, bound *= 10) {
            for (; 1L * b * b * b < bound; ++b) {
                int cube = b * b * b;
                for (int r = 0; r < MOD; ++r) {
                    if (square[r]) buckets.get((cube + r) % MOD).add(cube);
                }
            }
            if (digits > 1 && digits % 2 == 1) start *= 10;
            for (int half = start; half < 10 * start; ++half) {
                int x = half;
                int tail = digits % 2 == 0 ? half : half / 10;
                for (; tail > 0; tail /= 10) x = x * 10 + tail % 10;
                int ways = 0;
                for (int cube : buckets.get(x % MOD)) {
                    int diff = x - cube;
                    if (diff < 4) break;
                    int r = (int) Math.sqrt(diff);
                    if (r * r == diff && ++ways > 4) break;
                }
                if (ways == 4) {
                    total += x;
                    if (--wanted == 0) return total;
                }
            }
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(5));
    }
}
