class Solver {
    static long solve(int n) {
        final long mod = 1000000000000000000L;
        long[] remaining = new long[n+1];
        int[] largest = new int[n+1];
        for (int i = 1; i <= n; ++i) remaining[i] = (long)4*i*i+1;
        long total = 0;
        for (int i = 1; i <= n; ++i) {
            long p = remaining[i];
            total = (total+(p > largest[i] ? p : largest[i]))%mod;
            // Neither residue recurs within the range when p > n+i.
            if (p <= 1 || p > n+i) continue;
            for (int sign = -1; sign <= 1; sign += 2) {
                for (int j = (int)p+sign*i; j <= n; j += (int)p) {
                    if (p > largest[j]) largest[j] = (int)p;
                    while (remaining[j]%p == 0) remaining[j] /= p;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%018d%n", solve(10000000));
    }
}
