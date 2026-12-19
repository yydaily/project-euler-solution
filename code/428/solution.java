import java.util.HashMap;

class Solver {
    static final HashMap<Integer, Long> cacheG = new HashMap<>();
    static final HashMap<Integer, Long> cacheH = new HashMap<>();

    static long g(int n) {
        if (cacheG.containsKey(n)) return cacheG.get(n);
        long total = 0;
        for (int a = 1; (long) a * a * a <= n; a++) {
            int q = n / a;
            total += 1 + 3L * (q / a - a);
            for (int b = a + 1; b * b <= q; b++)
                total += 3 + 6L * (q / b - b);
        }
        for (int d = 2; d * d <= n; d++) total -= g(n / (d * d));
        cacheG.put(n, total);
        return total;
    }

    static long h(int n) {
        if (cacheH.containsKey(n)) return cacheH.get(n);
        long total = 0;
        for (int a = 1; (long) a * a * a <= n; a++) {
            if (a % 3 == 0) continue;
            int x = a % 3 == 1 ? 1 : -1;
            int q = n / a;
            for (int b = a; b * b <= q; b++) {
                if (b % 3 == 0) continue;
                int y = b % 3 == 1 ? 1 : -1;
                int top = q / b;
                // Number and character sum of possible c > b.
                long count = top - top / 3 - b + b / 3;
                int balance = (top % 3 == 1 ? 1 : 0) - (b % 3 == 1 ? 1 : 0);
                if (a == b) total += 1 + count + 2 * x * balance;
                else total += 1 + 2 * x * y + 2 * (x * y * count + (x + y) * balance);
            }
        }
        for (int d = 2; d * d <= n; d++)
            if (d % 3 != 0) total -= h(n / (d * d));
        cacheH.put(n, total);
        return total;
    }

    static long four(int n) {
        return n == 0 ? 0 : 3 * g(n) - g(n / 2) - four(n / 2);
    }

    static long two(int n) {
        return n == 0 ? 0 : 2 * g(n) - two(n / 2);
    }

    static long twelve(int n) {
        return n == 0 ? 0 : 2 * four(n) - twelve(n / 3);
    }

    static long restricted(int n) {
        if (n == 0) return 0;
        return four(n) - 2 * four(n / 3) + four(n / 9) - restricted(n / 3);
    }

    public static void main(String[] args) {
        int n = 1000000000;
        long sum = two(n) + twelve(n) + four(n / 3) + (restricted(n) - h(n)) / 2;
        System.out.println(sum);
    }
}
