class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long solve(int n) {
        if (n < 2) return 0;
        // Index i represents 2*i+1.
        boolean[] composite = new boolean[n/2];
        composite[0] = true;
        for (int d = 3; d*d < n; d += 2)
            if (!composite[d/2])
                for (int i = d*d/2; i < n/2; i += d) composite[i] = true;

        long total = 0;
        // The only odd k uses u = 1 and even v.
        for (int v = 2; 3*v*v <= n; v += 2) {
            int b = 3*v-1, c = 3*v*v-1;
            if (!composite[b/2] && !composite[c/2]) total += 2+b+c;
        }
        int[] candidates = new int[(int)Math.sqrt(n)+1];
        for (int k = 2; k <= n/4; k += 2) {
            int count = 0;
            for (int v = 1; k*v*v <= n; ++v) {
                int c = k*v*v-1;
                if (composite[c/2]) continue;
                // Earlier candidates already have a prime first term.
                for (int j = 0; j < count; j++) {
                    int u = candidates[j];
                    int b = k*u*v-1;
                    if (!composite[b/2] && gcd(u,v) == 1) total += k*u*u-1+b+c;
                }
                candidates[count++] = v;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
