class Solver {
    static final long MOD = 1000000000;

    static long solve(int n) {
        int limit = (n-1)/2;
        boolean[] composite = new boolean[limit+1];
        double[] score = new double[limit+1];
        // Odd prime p=2i+1 contributes once at each step i*p^a.
        for (int i = 1; i <= limit; i++) {
            if (composite[i]) continue;
            int p = 2*i+1;
            if ((long)p*p <= n)
                for (int j = p*p/2; j <= limit; j += p) composite[j] = true;
            double weight = Math.log(p);
            for (long step = i; step <= limit; step *= p)
                for (long j = step; j <= limit; j += step) score[(int)j] += weight;
        }
        double log2 = Math.log(2.0);
        for (int step = 2; step <= limit; step *= 2)
            for (int j = step; j <= limit; j += step) score[j] += log2;

        int best = 1;
        for (int i = 2; i <= limit; i++)
            if (score[i] > score[best]) best = i;
        for (int i = 1; i <= limit; i++)
            if (i != best && score[best]-score[i] < 1e-6)
                throw new IllegalStateException("ambiguous comparison");

        long result = 8;
        for (int t = best; t%2 == 0; t /= 2) result = result*2%MOD;
        for (int i = 1; i <= best; i++) {
            if (best%i != 0 || composite[i]) continue;
            int p = 2*i+1;
            for (long step = i; best%step == 0; step *= p)
                result = result*p%MOD;
        }
        return (result+1)%MOD;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(20000000));
    }
}
