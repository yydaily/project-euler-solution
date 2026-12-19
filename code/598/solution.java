class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static boolean smooth(long x, int limit) {
        for (int p = 2; p <= limit && x > 1; ++p)
            while (x%p == 0) x /= p;
        return x == 1;
    }

    record Ratio(long a, long b) {}

    static long solve(int n) {
        int[] exponents = new int[n+1];
        int size = 0;
        long remaining = 1;
        boolean square = true;
        for (int p = 2; p <= n; ++p) {
            int d = 2;
            while (d*d <= p && p%d != 0) ++d;
            if (d*d <= p) continue;
            int e = 0;
            for (int x = n/p; x > 0; x /= p) e += x;
            exponents[size++] = e;
            remaining *= e+1;
            if (e%2 != 0) square = false;
        }

        var states = new java.util.HashMap<Ratio, Long>();
        states.put(new Ratio(1, 1), 1L);
        for (int i = 0; i < size; ++i) {
            int e = exponents[i], limit = 1 + exponents[i+1];
            remaining /= e+1;
            var next = new java.util.HashMap<Ratio, Long>();
            for (var entry : states.entrySet()) {
                long a = entry.getKey().a, b = entry.getKey().b, ways = entry.getValue();
                for (int k = 0; k <= e; ++k) {
                    long x = a*(k+1), y = b*(e-k+1);
                    long g = gcd(x, y);
                    x /= g;
                    y /= g;
                    if (x > remaining || y > remaining) continue;
                    if (!smooth(x, limit) || !smooth(y, limit)) continue;
                    if (x > y) { long tmp = x; x = y; y = tmp; }
                    next.merge(new Ratio(x, y), ways, Long::sum);
                }
            }
            states = next;
        }
        long ordered = states.getOrDefault(new Ratio(1, 1), 0L);
        return (ordered + (square ? 1 : 0))/2;
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
