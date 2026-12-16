class Solver {
    public static void main(String[] args) {
        int best = 0;
        for (int a = 1; a < 100; a++) {
            if (a % 10 == 0) {
                continue;  // (10k)^b only appends zeros to k^b.
            }

            // Least significant digit first. Every power is below 100^99 = 10^198.
            int[] digits = new int[198];
            digits[0] = 1;
            int length = 1;
            for (int b = 1; b < 100; b++) {
                int carry = 0, sum = 0;
                for (int i = 0; i < length; i++) {
                    int product = digits[i] * a + carry;
                    digits[i] = product % 10;
                    carry = product / 10;
                    sum += digits[i];
                }
                while (carry > 0) {
                    digits[length++] = carry % 10;
                    sum += carry % 10;
                    carry /= 10;
                }
                best = Math.max(best, sum);
            }
        }
        System.out.println(best);
    }
}
