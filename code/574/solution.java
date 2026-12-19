import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

class Solver {
    static List<BigInteger> sums(List<BigInteger> weights, BigInteger mod) {
        List<BigInteger> values = new ArrayList<>();
        values.add(BigInteger.ZERO);
        for (BigInteger w : weights) {
            int size = values.size();
            for (int j = 0; j < size; ++j)
                values.add(values.get(j).add(w).mod(mod));
        }
        return values;
    }

    static BigInteger verify(int p, List<Integer> primes) {
        BigInteger prime = BigInteger.valueOf(p), mod = BigInteger.ONE;
        for (int q : primes)
            if (q*q < p) mod = mod.multiply(BigInteger.valueOf(q));
        if (mod.compareTo(prime.multiply(prime)) <= 0) {
            long m = mod.longValueExact();
            for (long a = (p+1)/2; a <= p+m; ++a)
                if (a%p != 0 && a*(a-p)%m == 0) return BigInteger.valueOf(a);
        }

        List<BigInteger> weights = new ArrayList<>();
        for (int q : primes) {
            if (q*q >= p) break;
            BigInteger factor = BigInteger.valueOf(q);
            BigInteger m = mod.divide(factor);
            weights.add(m.multiply(prime.multiply(m.modInverse(factor)).mod(factor)));
        }
        int mid = weights.size()/2;
        List<BigInteger> right = sums(weights.subList(mid, weights.size()), mod);
        Collections.sort(right);
        BigInteger best = mod;
        for (BigInteger x : sums(weights.subList(0, mid), mod)) {
            for (BigInteger offset : List.of(x, x.subtract(mod))) {
                int i = Collections.binarySearch(right, prime.subtract(offset));
                i = i < 0 ? -i-1 : i+1;
                for (; i < right.size(); ++i) {
                    BigInteger a = offset.add(right.get(i));
                    if (a.mod(prime).signum() != 0) {
                        best = best.min(a);
                        break;
                    }
                }
            }
        }
        return best;
    }

    public static void main(String[] args) {
        List<Integer> primes = new ArrayList<>();
        BigInteger total = BigInteger.ZERO;
        for (int p = 2; p < 3800; ++p) {
            boolean prime = true;
            for (int q : primes) {
                if (q*q > p) break;
                if (p%q == 0) { prime = false; break; }
            }
            if (prime) {
                primes.add(p);
                total = total.add(verify(p, primes));
            }
        }
        System.out.println(total);
    }
}
