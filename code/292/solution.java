import java.util.*;

class Solver {
    static final int LIMIT = 120;
    static final int HALF = LIMIT / 2;

    // Each length has its own table, keyed only by displacement.
    static int key(int x, int y) {
        return (x + HALF) * (HALF + 1) + y;
    }

    static int gcd(int a, int b) {
        while (b != 0) {
            int rem = a % b;
            a = b;
            b = rem;
        }
        return a;
    }

    static long solve() {
        List<int[]> dirs = new ArrayList<>();
        dirs.add(new int[]{1, 0, 1});
        dirs.add(new int[]{0, 1, 1});
        for (int a = 1; a < HALF; ++a) {
            for (int b = 1; b < HALF; ++b) {
                int c = (int) Math.sqrt(a * a + b * b);
                if (c <= HALF && c * c == a * a + b * b && gcd(a, b) == 1) {
                    dirs.add(new int[]{a, b, c});
                    dirs.add(new int[]{-a, b, c});
                }
            }
        }
        dirs.sort((a, b) -> b[2] - a[2]);

        List<Map<Integer, Long>> dp = new ArrayList<>();
        for (int len = 0; len <= LIMIT; ++len) dp.add(new HashMap<>());
        dp.get(0).put(key(0, 0), 1L);
        int degenerate = 1;
        for (int[] dir : dirs) {
            int dx = dir[0], dy = dir[1], cost = dir[2];
            degenerate += HALF / cost;
            // Extending in increasing length handles all multiples without copying dp.
            for (int len = cost; len <= LIMIT; ++len) {
                int rest = LIMIT - len;
                for (Map.Entry<Integer, Long> e : dp.get(len - cost).entrySet()) {
                    int id = e.getKey();
                    int x = id / (HALF + 1) - HALF + dx;
                    int y = id % (HALF + 1) + dy;
                    if (x * x + y * y <= rest * rest)
                        dp.get(len).merge(key(x, y), e.getValue(), Long::sum);
                }
            }
        }

        // For each displacement, maintain all partners of length at most LIMIT - len.
        Map<Integer, Long> remaining = new HashMap<>();
        for (Map<Integer, Long> row : dp)
            row.forEach((id, ways) -> remaining.merge(id, ways, Long::sum));
        long total = -degenerate;
        for (int len = 0; len <= LIMIT; ++len) {
            for (Map.Entry<Integer, Long> e : dp.get(len).entrySet())
                total += e.getValue() * remaining.get(e.getKey());
            dp.get(LIMIT - len).forEach((id, ways) -> remaining.merge(id, -ways, Long::sum));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
