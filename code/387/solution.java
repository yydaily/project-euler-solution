import java.util.BitSet;
import java.util.stream.IntStream;

class Solver {
    static final long LIMIT = 100000000000000L;
    static final int[] LAST = {1, 3, 7, 9};
    static final int[] PRIMES = sieve((int) Math.sqrt(LIMIT-1));

    static int[] sieve(int n) {
        BitSet composite = new BitSet((n+1)/2);
        IntStream.Builder primes = IntStream.builder();
        primes.add(2);
        for (int p = 3; p <= n; p += 2) {
            if (composite.get(p/2)) continue;
            primes.add(p);
            if (p <= n/p)
                for (int j = p*p/2; j < (n+1)/2; j += p) composite.set(j);
        }
        return primes.build().toArray();
    }

    static boolean prime(long x) {
        if (x < 2) return false;
        for (int p : PRIMES) {
            if ((long) p*p > x) break;
            if (x % p == 0) return false;
        }
        return true;
    }

    static long visit(long x, int digits) {
        long total = 0, base = 10*x;
        if (prime(x/digits)) {
            for (int d : LAST)
                if (base+d < LIMIT && (digits+d)%3 != 0 && prime(base+d)) total += base+d;
        }
        // Each longer prefix must be Harshad and leave room for a final digit.
        for (int d = 0; d <= 9; ++d) {
            long child = base+d;
            if (10*child >= LIMIT) break;
            if (child % (digits+d) == 0) total += visit(child, digits+d);
        }
        return total;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int x = 1; x <= 9; ++x) total += visit(x, x);
        System.out.println(total);
    }
}
