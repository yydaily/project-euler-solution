class Solver {
    static long lattice(long x) {
        int r = (int)Math.sqrt(x/2);
        long total = 0;
        for (int a = 1; a <= r; ++a)
            total += (long)Math.sqrt(x-(long)a*a);
        return 2*total-(long)r*r+(long)Math.sqrt(x);
    }

    static long solve(long n) {
        int limit = (int)Math.sqrt(n);
        // Each composite is built once with its least prime factor.
        byte[] coeff = new byte[limit+1];
        java.util.Arrays.fill(coeff, (byte)-128);
        int[] primes = new int[(int)Math.sqrt(limit)+1];
        int count = 0;
        coeff[1] = 1;
        for (int i = 2; i <= limit; i++) {
            if (coeff[i] == -128) {
                coeff[i] = (byte)(i == 2 ? -1 : (i%4 == 1 ? -2 : 0));
                if ((long)i*i <= limit) primes[count++] = i;
            }
            for (int k = 0; k < count; k++) {
                int p = primes[k];
                if ((long)i*p > limit) break;
                int j = i*p;
                if (i%p != 0) {
                    coeff[j] = (byte)(coeff[i]*coeff[p]);
                } else {
                    int t = i/p;
                    int second = p == 2 ? 0 : (p%4 == 1 ? 1 : -1);
                    coeff[j] = (byte)(t%p == 0 ? 0 : coeff[t]*second);
                    break;
                }
            }
        }
        long total = 0, last = 0, points = 0;
        for (int d = 1; d <= limit; ++d) {
            if (coeff[d] == 0) continue;
            long x = n/((long)d*d);
            if (x != last) {
                last = x;
                points = lattice(x);
            }
            total += coeff[d]*points;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
