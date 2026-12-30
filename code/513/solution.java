class Solver {
    static long solve(int n) {
        int[] mu = new int[n+1];
        mu[1] = 1;
        long total = 0;
        for (int d = 1; d <= n/2; d++) {
            if (mu[d] == 0) continue;
            for (int j = 2*d; j <= n; j += d) mu[j] -= mu[d];
            int limit = n/d, bound = 3*limit/2;
            long ways = 0;
            for (int q = 2; q*q <= bound; q++) {
                for (int p = 1; p < q; p++) {
                    int step = (d&1) != 0 && ((p|q)&1) != 0 ? 2 : 1;
                    int stride = (d&1) != 0 && ((p+q)&1) != 0 ? 2 : 1;
                    // Write each lower bound as s >= max(base, u*r/v).
                    boolean small = 3*p*p <= q*q;
                    for (int swap = 0; swap <= (small ? 1 : 0); swap++) {
                        int base = q+swap;
                        int u = swap == 1 ? 3*p+q : (small ? q : 3*p-q);
                        int v = swap == 1 ? q+p : (small ? p : q-p);
                        int first = Math.max(swap == 1 ? p+1 : 1, (q*base-limit+p-1)/p);
                        first += (-first)&(stride-1);
                        int last = limit*v/(q*u-p*v);
                        for (int r = first; r <= last; r += stride) {
                            int end = (limit+p*r)/q;
                            if (swap == 1) end = Math.min(end, q*r/p);
                            int lo = Math.max(base, (u*r+v-1)/v);
                            lo += (r-lo)&(step-1);
                            if (lo <= end) ways += (end-lo)/step+1;
                        }
                    }
                }
            }
            total += mu[d]*ways;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
