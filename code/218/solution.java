class Solver {
    static void verify(int modulus, int divisor) {
        boolean[] square = new boolean[modulus];
        for (int k = 0; k < modulus; k++) square[k * k % modulus] = true;
        for (int m = 0; m < modulus; m++) {
            for (int n = 0; n < modulus; n++) {
                if (!square[(m * m + n * n) % modulus]) continue;
                int area = m * n * (m * m - n * n);
                if (area % divisor != 0) throw new ArithmeticException("Unexpected residue");
            }
        }
    }

    public static void main(String[] args) {
        // These exhaust all residue classes, regardless of the hypotenuse bound.
        verify(8, 4);
        verify(3, 3);
        verify(7, 7);
        // Every admissible area is divisible by lcm(6, 28) = 84.
        System.out.println(0);
    }
}
