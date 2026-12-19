import java.math.BigInteger;

class Solver {
    static int solve(int exponent) {
        BigInteger limit = BigInteger.TEN.pow(exponent).shiftLeft(1);
        int total = 0;
        for (int d = 1; d <= 100; ++d) {
            for (int seed = 1; seed <= d; ++seed) {
                int square = d*d + 3*seed*seed;
                int root = (int)Math.sqrt(square);
                if (root*root != square) continue;
                BigInteger x = BigInteger.valueOf(root), y = BigInteger.valueOf(seed);
                while (true) {
                    BigInteger next = x.shiftLeft(1).add(y.multiply(BigInteger.valueOf(3)));
                    if (next.compareTo(limit) > 0) break;
                    y = x.add(y.shiftLeft(1));
                    x = next;
                    if (!x.testBit(0)) ++total;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
