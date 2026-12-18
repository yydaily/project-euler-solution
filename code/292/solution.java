import java.util.*;

class Solver {
    static final int LIMIT = 120;
    static final int HALF = LIMIT / 2;

    // Pack displacement and length. The distance bound gives |x|, y <= HALF.
    static int key(int x, int y, int length) {
        return ((x + HALF) * (HALF + 1) + y) * (LIMIT + 1) + length;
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

        Map<Integer, Long> dp = new HashMap<>();
        dp.put(key(0, 0, 0), 1L);
        int degenerate = 1;
        for (int[] dir : dirs) {
            int dx = dir[0], dy = dir[1], cost = dir[2];
            degenerate += HALF / cost;
            Map<Integer, Long> next = new HashMap<>(dp);
            for (Map.Entry<Integer, Long> entry : dp.entrySet()) {
                int id = entry.getKey();
                long ways = entry.getValue();
                int point = id / (LIMIT + 1);
                int x = point / (HALF + 1) - HALF, y = point % (HALF + 1);
                for (int len = id % (LIMIT + 1) + cost; len <= LIMIT; len += cost) {
                    x += dx;
                    y += dy;
                    if (x * x + y * y > (LIMIT - len) * (LIMIT - len))
                        break;
                    next.merge(key(x, y, len), ways, Long::sum);
                }
            }
            dp = next;
        }

        // The other half, after negation, must have the same displacement.
        long total = -degenerate;
        for (Map.Entry<Integer, Long> entry : dp.entrySet()) {
            int id = entry.getKey();
            long ways = entry.getValue();
            int len = id % (LIMIT + 1);
            for (int j = 0; j + len <= LIMIT; ++j) {
                total += ways * dp.getOrDefault(id - len + j, 0L);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
