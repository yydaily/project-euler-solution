import java.math.BigInteger;

class Solver {
    static BigInteger minimalX(int D) {
        int root = (int) Math.sqrt(D);
        if (root * root == D)
            return BigInteger.ZERO;

        int m = 0, d = 1;
        BigInteger previous = BigInteger.ZERO, current = BigInteger.ONE;
        for (int k = 1; ; k++) {
            int a = (root + m) / d;
            BigInteger next = current.multiply(BigInteger.valueOf(a)).add(previous);
            previous = current;
            current = next;

            m = a * d - m;
            d = (D - m * m) / d;
            // After k terms, p_k^2 - D*q_k^2 = (-1)^k * d.
            if (k % 2 == 0 && d == 1)
                return current;
        }
    }

    public static void main(String[] args) {
        BigInteger best = BigInteger.ZERO;
        int answer = 0;
        for (int D = 2; D <= 1000; D++) {
            BigInteger x = minimalX(D);
            if (x.compareTo(best) > 0) {
                best = x;
                answer = D;
            }
        }
        System.out.println(answer);
    }
}
