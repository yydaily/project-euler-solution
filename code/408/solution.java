class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static final int MOD = 1000000007;
    static int[] fac, inv;

    static long power(long x, int e) {
        long result = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) result = result * x % MOD;
            x = x * x % MOD;
        }
        return result;
    }

    static long ways(int x, int y) {
        return (long)fac[x + y] * inv[x] % MOD * inv[y] % MOD;
    }

    record Point(int x, int y) {}

    static long paths(int n) {
        fac = new int[2 * n + 1];
        inv = new int[n + 1];
        fac[0] = 1;
        for (int i = 1; i <= 2 * n; ++i) fac[i] = (int)((long)fac[i - 1] * i % MOD);
        inv[n] = (int)power(fac[n], MOD - 2);
        for (int i = n; i > 0; --i) inv[i - 1] = (int)((long)inv[i] * i % MOD);

        var points = new java.util.ArrayList<Point>();
        int root = (int)Math.sqrt(n);
        for (int m = 2; m * m <= 2 * root; ++m) {
            for (int r = 1 + m % 2; r < m; r += 2) {
                if (gcd(m, r) != 1) continue;
                int u = m * m - r * r, v = 2 * m * r;
                for (int k = 1; k * Math.max(u, v) <= root; ++k) {
                    int a = k * Math.min(u, v), b = k * Math.max(u, v);
                    points.add(new Point(a * a, b * b));
                }
            }
        }
        points.sort(java.util.Comparator.comparingInt(Point::x).thenComparingInt(Point::y));
        long[] first = new long[points.size()];
        long answer = ways(n, n);
        for (int i = 0; i < points.size(); ++i) {
            int x = points.get(i).x, y = points.get(i).y;
            long count = ways(x, y);
            for (int j = 0; j < i; ++j) {
                int a = points.get(j).x, b = points.get(j).y;
                if (b > y) continue;
                // Both reflections have the same number of remaining steps.
                long factors = (long) inv[x - a] * inv[y - b];
                if (b <= x) factors += (long) inv[x - b] * inv[y - a];
                long common = first[j] * fac[x + y - a - b] % MOD;
                count -= common * (factors % MOD) % MOD;
            }
            first[i] = (count % MOD + MOD) % MOD;
            answer -= 2 * first[i] * ways(n - x, n - y) % MOD;
        }
        return (answer % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(paths(10000000));
    }
}
