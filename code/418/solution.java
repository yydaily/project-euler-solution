import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Collections;
import static java.math.BigInteger.valueOf;

class Solver {
    static final long CAP = 1_000_000_000_000_000_000L;

    static ArrayList<Long> divisors(int lo, int hi) {
        var values = new ArrayList<Long>();
        values.add(1L);
        for (int p = lo; p <= hi; ++p) {
            boolean prime = true;
            for (int j = 2; j * j <= p; ++j) if (p % j == 0) prime = false;
            if (!prime) continue;
            int e = 0;
            for (int n = 43 / p; n > 0; n /= p) e += n;
            int size = values.size();
            for (int i = 0; i < size; ++i) {
                long v = values.get(i);
                for (int j = 0; j < e && v <= CAP / p; ++j) values.add(v *= p);
            }
        }
        Collections.sort(values);
        return values;
    }

    static BigInteger mul(long a, long b) {
        return valueOf(a).multiply(valueOf(b));
    }

    public static void main(String[] args) {
        BigInteger n = BigInteger.ONE;
        for (int i = 2; i <= 43; ++i) n = n.multiply(valueOf(i));
        var left = divisors(2, 7);
        var right = divisors(8, 43);
        long root = 1, upper = CAP;
        while (upper - root > 1) {
            long mid = (root + upper) / 2;
            if (valueOf(mid).pow(3).compareTo(n) <= 0) root = mid;
            else upper = mid;
        }
        for (long width = root / 100000; width < root; width *= 2) {
            long low = root - width, high = root + width;
            var near = new ArrayList<Long>();
            for (long x : left) {
                int i = Collections.binarySearch(right, (low + x - 1) / x);
                if (i < 0) i = -1 - i;
                while (i < right.size() && right.get(i) <= high / x)
                    near.add(x * right.get(i++));
            }
            Collections.sort(near);
            long a = 0, b = 0, c = 0;
            for (int i = 0; i < near.size() && near.get(i) <= root; ++i) {
                long first = near.get(i);
                BigInteger product = n.divide(valueOf(first));
                for (int j = i; j < near.size(); ++j) {
                    long middle = near.get(j);
                    if (mul(middle, middle).compareTo(product) > 0) break;
                    var qr = product.divideAndRemainder(valueOf(middle));
                    if (qr[1].signum() != 0 || qr[0].compareTo(valueOf(high)) > 0) continue;
                    long last = qr[0].longValueExact();
                    if (a == 0 || mul(last, a).compareTo(mul(c, first)) < 0) {
                        a = first;
                        b = middle;
                        c = last;
                    }
                }
            }
            if (a != 0 && mul(low, c).compareTo(mul(root, a)) <= 0
                       && mul(high, a).compareTo(mul(root + 1, c)) >= 0) {
                System.out.println(a + b + c);
                return;
            }
        }
        throw new AssertionError("Search bound exhausted");
    }
}
