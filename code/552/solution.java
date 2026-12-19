class Solver {
    static long inverse(long a, long p) {
        long b = p, x = 1, y = 0;
        while (b != 0) {
            long r = a%b, next = x-a/b*y;
            a = b;
            b = r;
            x = y;
            y = next;
        }
        return x < 0 ? x+p : x;
    }

    static long solve(int n) {
        boolean[] composite = new boolean[n+1];
        int[] primes = new int[n];
        int size = 0;
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            primes[size++] = p;
            if (p <= n/p)
                for (int j = p*p; j <= n; j += p) composite[j] = true;
        }
        long[] residues = new long[size], products = new long[size], found = new long[size];
        java.util.Arrays.fill(products, 1);
        long total = 0;
        for (int i = 0; i < size; ++i) {
            int p = primes[i];
            total += found[i];
            long digit = (i+1+p-residues[i])*inverse(products[i], p)%p;
            // Track only residues modulo primes whose constraints are still pending.
            for (int j = i+1; j < size; ++j) {
                int q = primes[j];
                residues[j] = (residues[j]+products[j]*digit)%q;
                products[j] = products[j]*p%q;
                if (residues[j] == 0) found[j] = q;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(300000));
    }
}
