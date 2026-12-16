import java.math.BigInteger;

class Solver {
    public static void main(String[] args) {
        // Each non-square in 1..100 has exactly one integer digit.
        BigInteger scale = BigInteger.TEN.pow(2 * 99);
        int total = 0;
        for (int n = 1, next = 1; n <= 100; n++) {
            if (n == next * next) {
                next++;
                continue;
            }
            String digits = scale.multiply(BigInteger.valueOf(n)).sqrt().toString();
            for (int i = 0; i < digits.length(); i++)
                total += digits.charAt(i) - '0';
        }
        System.out.println(total);
    }
}
