class Solver {
    private static final int[] DIVISORS = {2, 3, 5, 7, 11, 13, 17};

    private static long search(int[] digits, int pos, int used) {
        if (pos < 0) {
            long number = 0;
            for (int digit : digits) {
                number = number * 10 + digit;
            }
            return number;
        }

        long total = 0;
        for (int digit = 0; digit <= 9; digit++) {
            int bit = 1 << digit;
            if ((used & bit) != 0 || (pos == 0 && digit == 0)) {
                continue;
            }

            // Fill right to left, checking each new triple starting with the divisor 17.
            if (pos >= 1 && pos <= 7) {
                int triple = 100 * digit + 10 * digits[pos + 1] + digits[pos + 2];
                if (triple % DIVISORS[pos - 1] != 0) {
                    continue;
                }
            }
            digits[pos] = digit;
            total += search(digits, pos - 1, used | bit);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(search(new int[10], 9, 0));
    }
}
