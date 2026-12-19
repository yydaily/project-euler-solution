class Solver {
    static final long MOD = 1000000000;

    static long solve(int n) {
        boolean[] composite = new boolean[n+1];
        var weights = new java.util.HashMap<Long, Long>();
        weights.put(2L, 1L);
        int singles = 0;
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            if (p > n/p) {
                ++singles;
                continue;
            }
            for (int j = p*p; j <= n; j += p) composite[j] = true;
            int e = 1;
            for (int power = p; power <= n/p; power *= p) ++e;
            var next = new java.util.HashMap<Long, Long>();
            for (var entry : weights.entrySet()) {
                long v = entry.getKey(), w = entry.getValue();
                long reduced = 1;
                for (int j = 0; j < e; ++j) reduced = reduced*v%MOD;
                long full = reduced*v%MOD;
                next.put(full, (next.getOrDefault(full, 0L)+w)%MOD);
                next.put(reduced, (next.getOrDefault(reduced, 0L)-w+MOD)%MOD);
            }
            weights = next;
        }

        // Coefficients of (z-1)^singles, with no modular division.
        long[] coeff = new long[singles+1];
        coeff[0] = 1;
        for (int i = 1; i <= singles; ++i) {
            for (int j = i; j > 0; --j) coeff[j] = (coeff[j-1]-coeff[j]+MOD)%MOD;
            coeff[0] = MOD-coeff[0];
        }
        long total = 0;
        for (var entry : weights.entrySet()) {
            long v = entry.getKey(), w = entry.getValue();
            long subtotal = 0;
            for (long c : coeff) {
                subtotal = (subtotal + c*v)%MOD;
                v = v*v%MOD;
            }
            total = (total + w*subtotal)%MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(50000));
    }
}
