import java.math.BigInteger;

class Solver {
    public static void main(String[] args) {
        // Numerators before and at the first convergent, [2].
        BigInteger previous = BigInteger.ONE;
        BigInteger current = BigInteger.valueOf(2);
        for (int i = 2; i <= 100; i++) {
            int coefficient = (i % 3 == 0) ? 2 * (i / 3) : 1;
            BigInteger next = current.multiply(BigInteger.valueOf(coefficient)).add(previous);
            previous = current;
            current = next;
        }

        int sum = 0;
        for (char digit : current.toString().toCharArray())
            sum += digit - '0';
        System.out.println(sum);
    }
}
