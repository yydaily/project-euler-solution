import java.util.HashMap;
import java.util.Map;

class Solver {
    private static final Map<Integer, Long> memo = new HashMap<>();

    // Sum 2a over coprime positive pairs inside the quarter circle.
    static long primitiveWeight(int m) {
        Long cached = memo.get(m);
        if (cached != null) return cached;
        long total = 0;
        for (int b = 1; b * b <= m; ++b) {
            long a = (long) Math.sqrt(m - b * b);
            total += a * (a + 1);
        }
        for (int d = 2; 2 * d * d <= m; ++d) {
            total -= d * primitiveWeight(m / (d * d));
        }
        memo.put(m, total);
        return total;
    }

    // Sum d over all positive pairs (d, k) with d*k <= m.
    static long divisorSum(int m) {
        long root = (long) Math.sqrt(m), total = 0;
        for (int i = 1; i <= root; ++i) {
            long q = m / i;
            total += i * q + (q * (q + 1) - root * (root + 1)) / 2;
        }
        return total;
    }

    public static void main(String[] args) {
        final int n = 100000000;
        long total = divisorSum(n), previous = 0;
        for (int left = 2, right; left <= n; left = right + 1) {
            int q = n / left;
            right = n / q;
            long current = primitiveWeight(right);
            total += (current - previous) * divisorSum(q);
            previous = current;
        }
        System.out.println(total);
    }
}
