import java.util.*;
import java.math.BigInteger;
class Solver {
    static long bound(int n) {
        int odd = n;
        while (odd%2 == 0) odd /= 2;
        if (odd == 1) return 1;
        long power = 2;
        while (power%odd != 1 && power%odd != odd-1) power *= 2;
        return (power-1)*(n/odd);
    }

    static List<Long> divisors(long v) {
        List<Long> out = new ArrayList<>();
        out.add(1L);
        for (long p = 2; v > 1; ++p) {
            if (p*p > v) p = v;
            int size = out.size();
            long power = 1;
            while (v%p == 0) {
                v /= p;
                power *= p;
                for (int i = 0; i < size; ++i) out.add(out.get(i)*power);
            }
        }
        Collections.sort(out);
        return out;
    }

    static BigInteger fixedCount(int n, long steps) {
        BigInteger one = BigInteger.ONE, mask = one.shiftLeft(n).subtract(one), v = one;
        int shift = 1;
        while (steps > 0) {
            if (steps%2 == 1) {
                BigInteger left = v.shiftLeft(shift).or(v.shiftRight(n-shift));
                BigInteger right = v.shiftRight(shift).or(v.shiftLeft(n-shift));
                v = left.xor(right).and(mask);
            }
            steps /= 2;
            shift = 2*shift%n;
        }
        BigInteger a = one.shiftLeft(n).or(one), b = v.xor(one);
        while (b.signum() != 0) {
            if (a.bitLength() < b.bitLength()) {
                BigInteger tmp = a;
                a = b;
                b = tmp;
            }
            if (b.signum() != 0) a = a.xor(b.shiftLeft(a.bitLength()-b.bitLength()));
        }
        return one.shiftLeft(a.bitLength()-1);
    }

    static long solve(int limit) {
        Set<Long> periods = new HashSet<>();
        for (int n = 3; n <= limit; ++n) {
            Map<Long,BigInteger> counts = new HashMap<>();
            for (long k : divisors(bound(n))) {
                BigInteger exact = fixedCount(n,k);
                for (Map.Entry<Long,BigInteger> e : counts.entrySet())
                    if (k%e.getKey() == 0) exact = exact.subtract(e.getValue());
                if (exact.signum() > 0) {
                    counts.put(k,exact);
                    periods.add(k);
                }
            }
        }
        long total = 0;
        for (long k : periods) total += k;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
