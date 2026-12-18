import java.util.*;

class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long count(int limit) {
        Map<Integer, List<Integer>> heights = new HashMap<>();
        for (int m = 2; m * m < limit; ++m) {
            for (int n = 1 + m % 2; n < m; n += 2) {
                int c = m * m + n * n;
                if (c >= limit)
                    break;
                if (gcd(m, n) != 1)
                    continue;
                int a = m * m - n * n, b = 2 * m * n;
                for (int k = 1; k * c < limit; ++k) {
                    heights.computeIfAbsent(k * a, w -> new ArrayList<>()).add(k * b);
                    heights.computeIfAbsent(k * b, w -> new ArrayList<>()).add(k * a);
                }
            }
        }

        long result = 0;
        for (List<Integer> group : heights.values()) {
            int size = group.size();
            for (int i = 0; i < size; ++i) {
                long a = group.get(i);
                for (int j = 0; j < i; ++j) {
                    long b = group.get(j);
                    if (a * b % (a + b) == 0)
                        ++result;
                }
            }
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(count(1000000));
    }
}
