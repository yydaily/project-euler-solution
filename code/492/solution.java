class Solver {
    static long residue(long p, long n) {
        // The roots are either in F_p or exchanged by Frobenius.
        long r = p%13;
        boolean split = r == 1 || r == 3 || r == 4 || r == 9 || r == 10 || r == 12;
        long period = split ? p-1 : p+1;
        long exponent = 1, base = 2;
        for (long k = n-1; k > 0; k >>= 1) {
            if ((k&1) != 0) exponent = exponent*base%period;
            base = base*base%period;
        }

        // Consecutive traces V(j) and V(j+1).
        long a = 2, b = 11, bit = 1;
        while (bit <= exponent) bit *= 2;
        for (bit >>= 1; bit > 0; bit >>= 1) {
            long cross = (a*b-11+p)%p;
            if ((exponent&bit) != 0) {
                a = cross;
                b = (b*b-2+p)%p;
            } else {
                a = (a*a-2+p)%p;
                b = cross;
            }
        }
        long inv6 = p%6 == 1 ? (5*p+1)/6 : (p+1)/6;
        return (a-5+p)*inv6%p;
    }

    static long solve(int x, int y, long n) {
        int limit = (int)Math.sqrt(x+y);
        boolean[] small = new boolean[limit+1], composite = new boolean[y+1];
        for (int p = 2; p <= limit; p++) {
            if (small[p]) continue;
            for (int j = p*p; j <= limit; j += p) small[j] = true;
            for (int j = (p-x%p)%p; j <= y; j += p) composite[j] = true;
        }
        long total = 0;
        for (int i = 0; i <= y; i++)
            if (!composite[i]) total += residue(x+i, n);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000, 10000000, 1000000000000000L));
    }
}
