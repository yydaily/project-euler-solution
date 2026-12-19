class Solver {
    static long pairs(long x) {
        int limit = (int)Math.sqrt(x/2);
        long total = 0;
        for (int a = 1; a <= limit; ++a) {
            int b = (int)Math.sqrt(x-(long)a*a);
            total += (b-a+1)/2;
        }
        return total;
    }

    static long solve(long n) {
        int limit = (int)Math.sqrt(n/5);
        int size = limit/2+1;
        byte[] mu = new byte[size];
        java.util.Arrays.fill(mu, (byte)1);
        boolean[] composite = new boolean[size];
        // Index i represents 2*i+1.
        for (int p = 3; p <= limit; p += 2) {
            if (composite[p/2]) continue;
            for (int i = p/2; i < size; i += p) {
                mu[i] = (byte)(-mu[i]);
                composite[i] = true;
            }
            long square = (long)p*p;
            for (long i = square/2; i < size; i += square) mu[(int)i] = 0;
        }
        long total = 0, last = 0, count = 0;
        for (int d = 1; d <= limit; d += 2) {
            if (mu[d/2] == 0) continue;
            long x = n/((long)d*d);
            if (x != last) {
                last = x;
                count = pairs(x);
            }
            total += mu[d/2]*count;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(3141592653589793L));
    }
}
