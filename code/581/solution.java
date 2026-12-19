class Solver {
    static final int[] primes = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47};
    // https://11011110.github.io/blog/2007/03/23/smooth-pairs.html
    static final long BOUND = 1109496723125L;

    static boolean smooth(long n) {
        for (int p : primes)
            while (n%p == 0) n /= p;
        return n == 1;
    }

    static long solve() {
        long[] products = new long[1 << 15];
        products[0] = 1;
        int size = 1;
        for (int p : primes) {
            for (int j = 0; j < size; ++j) products[j+size] = products[j]*p;
            size *= 2;
        }
        long total = 0;
        int count = 0;
        for (int j = 1; j < size; ++j) {
            long d = products[j], root = (long)Math.sqrt(d);
            while (root*root > d) --root;
            while ((root+1)*(root+1) <= d) ++root;
            long a = root, m = 0, den = 1, prev = 0, x = 1;
            boolean positive = false;
            while (a <= (2*BOUND+1-prev)/x) {
                long next = a*x + prev;
                prev = x;
                x = next;
                m = den*a - m;
                den = (d - m*m)/den;
                if (positive && den == 1 && x%2 == 1) {
                    long n = x/2;
                    if (smooth(n) && smooth(n+1)) {
                        total += n;
                        ++count;
                    }
                }
                positive = !positive;
                a = (root + m)/den;
            }
        }
        if (count != 1502) throw new ArithmeticException("incomplete enumeration");
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
