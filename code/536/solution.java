class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static int[] primes;
    static boolean[] prime;
    static int count;

    static long search(long limit, long a, long period, int start) {
        // The last factor r satisfies a*r = -3 (mod period).
        long g = gcd(a, period);
        if (3%g != 0) return 0;
        long step = period/g, end = Math.min(limit/a, a+4);
        long total = 0, lower = primes[start];
        if (lower <= end) {
            long u = a/g, v = step, x = 1, y = 0;
            while (v != 0) {
                long next = x-(u/v)*y, rem = u%v;
                x = y;
                y = next;
                u = v;
                v = rem;
            }
            long first = lower+((-(3/g)*x-lower)%step+step)%step;
            for (long r = first; r <= end; r += step)
                if ((a+3)%(r-1) == 0 && prime[(int)r]) total += a*r;
        }
        for (int j = start; j < count; ++j) {
            long p = primes[j];
            if (p*p > limit/a) break;
            long next = period/gcd(period, p-1)*(p-1);
            total += search(limit, a*p, next, j+1);
        }
        return total;
    }

    static long solve(long n) {
        int size = (int)Math.sqrt(n)+10;
        prime = new boolean[size];
        java.util.Arrays.fill(prime, true);
        primes = new int[size];
        count = 0;
        for (int p = 2; p < size; ++p) {
            if (!prime[p]) continue;
            primes[count++] = p;
            if ((long)p*p < size)
                for (int i = p*p; i < size; i += p) prime[i] = false;
        }
        primes[count] = size;
        return 3+search(n, 1, 1, 1); // include 1 and 2 separately
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
