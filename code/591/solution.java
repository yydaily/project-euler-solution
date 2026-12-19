import java.math.BigInteger;
import static java.math.BigInteger.valueOf;

class Solver {
    static final BigInteger SCALE = BigInteger.TEN.pow(21);
    static final BigInteger PI = new BigInteger("3141592653589793238462");

    static long closest(long d, long limit) {
        long root = (long)Math.sqrt(d), a = root, m = 0, den = 1;
        long p = 1, q = 0, u = 0, v = 1;
        while (q <= 2*limit) {
            long next = a*p+u;
            u = p;
            p = next;
            next = a*q+v;
            v = q;
            q = next;
            m = den*a-m;
            den = (d-m*m)/den;
            a = (root+m)/den;
        }
        BigInteger num = valueOf(p), mod = valueOf(q);
        BigInteger inverse = num.modInverse(mod);
        BigInteger[] parts = PI.multiply(mod).divideAndRemainder(SCALE);
        long center = parts[0].longValueExact();
        double fraction = parts[1].doubleValue()/SCALE.doubleValue();
        double delta = mod.pow(2).multiply(valueOf(d)).subtract(num.pow(2)).doubleValue()
                       / (q*Math.sqrt(d)+p);

        double best = Double.POSITIVE_INFINITY;
        long answer = 0;
        for (long r = 0; r <= best+2; ++r) {
            for (long t : new long[]{center-r, center+r+1}) {
                long b = valueOf(t).multiply(inverse).mod(mod).longValueExact();
                if (2*b > q) b -= q;
                a = valueOf(t).subtract(num.multiply(valueOf(b))).divide(mod).longValueExact();
                if (Math.abs(b) > limit || Math.abs(a) > limit) continue;
                double error = Math.abs(t-center - fraction + b*delta);
                if (error < best) {
                    best = error;
                    answer = Math.abs(a);
                }
            }
        }
        return answer;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int d = 2; d < 100; ++d) {
            int root = (int)Math.sqrt(d);
            if (root*root != d) total += closest(d, 10000000000000L);
        }
        System.out.println(total);
    }
}
