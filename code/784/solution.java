class Solver {
    static long inverse(long a, long m) {
        long x = 1, y = 0, b = m;
        while (b != 0) {
            long q = a/b, r = a%b, next = x-q*y;
            a = b;
            b = r;
            x = y;
            y = next;
        }
        return (x%m + m)%m;
    }

    static long solve(int n) {
        int limit = (n-1)/2;
        int[] factor = new int[limit+1];
        for (int i = 1; i <= limit; ++i) factor[i] = i;
        for (int p = 2; p*p <= limit; ++p)
            if (factor[p] == p)
                for (int j = p*p; j <= limit; j += p) factor[j] = p;

        long total = 0;
        long[] roots = new long[256];
        for (int d = 1; d <= limit; ++d) {
            roots[0] = d == 1 ? 1 : 0;
            int length = 1, left = d;
            long base = 1;
            while (left > 1) {
                int p = factor[left];
                long power = 1;
                while (left % p == 0) {
                    power *= p;
                    left /= p;
                }
                int ways = p != 2 || power == 4 ? 2 : (power == 2 ? 1 : 4);
                long inv = inverse(base, power);
                for (int i = 0; i < length; ++i) {
                    long x = roots[i];
                    for (int j = 0; j < ways; ++j) {
                        long target = (j%2 == 0 ? 1 : -1) + (j/2)*(power/2);
                        long shift = ((target-x)*inv % power + power) % power;
                        roots[i+j*length] = x + base*shift;
                    }
                }
                length *= ways;
                base *= power;
            }
            for (int i = 0; i < length; ++i) {
                long first = 2*d + roots[i];
                if (first > n) continue;
                long c = (n-first)/d + 1, tri = c*(c-1)/2;
                total += c*((first*first-1)/d) + 2*first*tri + d*tri*(2*c-1)/3;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000000));
    }
}
