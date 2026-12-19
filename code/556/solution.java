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
        short[] coeff = new short[limit+1];
        java.util.Arrays.fill(coeff, (short)1);
        boolean[] composite = new boolean[limit+1];
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            // Local coefficients of the Gaussian Mobius sum grouped by norm.
            int first = p == 2 ? -1 : (p%4 == 1 ? -2 : 0);
            int second = p == 2 ? 0 : (p%4 == 1 ? 1 : -1);
            for (int j = p; j <= limit; j += p) {
                composite[j] = true;
                int t = j/p;
                if (t%p != 0) coeff[j] *= first;
                else if ((t/p)%p != 0) coeff[j] *= second;
                else coeff[j] = 0;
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
