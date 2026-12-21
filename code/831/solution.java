import java.math.BigInteger;
class Solver {
    static BigInteger scaled(int m) {
        // Weights from [x^5] (1+x)^5 (3x+5x^2+5x^3+3x^4+x^5)^j.
        int[] weight = {1, 131, 733, 1305, 945, 243};
        BigInteger choose = BigInteger.ONE, sum = BigInteger.ONE;
        for (int j = 1; j <= 5; ++j) {
            choose = choose.multiply(BigInteger.valueOf(m-j+1)).divide(BigInteger.valueOf(j));
            sum = sum.add(choose.multiply(BigInteger.valueOf(weight[j])));
        }
        return sum;
    }

    static String solve(int m) {
        return scaled(m).toString(7).substring(0, 10);
    }

    public static void main(String[] args) {
        System.out.println(solve(142857));
    }
}
