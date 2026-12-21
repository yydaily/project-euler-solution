class Solver {
    static long root(long n) {
        long r = (long)Math.sqrt((double)n);
        if (r*r > n) return r-1;
        return (r+1)*(r+1) <= n ? r+1 : r;
    }

    static long count(long bound, boolean special, byte[] mu) {
        long total = 0;
        int first = special ? 9 : 1;
        int end = (int)root(bound/(2*first*first));
        for (int d = 1; d <= end; ++d) {
            if (mu[d] == 0 || (special && d%13 == 0)) continue;
            long limit = bound/((long)d*d), last = root(limit/2);
            long subtotal = 0;
            for (long q = first; q <= last; ++q) {
                if (special && q%13 == 0) continue;
                long lo = root(3*q*q);
                long disc = 13*q*q - 4*limit;
                long gap = disc <= 0 ? 1 : 1+root(disc-1);
                long hi = (5*q-gap)/2;
                if (hi <= lo) continue;
                if (special) subtotal += (hi+4*q)/13 - (lo+4*q)/13;
                else subtotal += hi-lo;
            }
            total += mu[d]*subtotal;
        }
        return total;
    }

    static long solve(long n) {
        if (n < 3) return 0;
        int size = (int)root(n/2);
        byte[] mu = new byte[size+1];
        java.util.Arrays.fill(mu, (byte)2);
        mu[1] = 1;
        for (int p = 2; p <= size; ++p) {
            if (mu[p] != 2) continue;
            for (int j = p; j <= size; j += p)
                mu[j] = (byte)(mu[j] == 2 ? -1 : -mu[j]);
            if ((long)p*p <= size)
                for (int j = p*p; j <= size; j += p*p) mu[j] = 0;
        }
        return count(n, false, mu) - count(n, true, mu) + count(13*n, true, mu);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
