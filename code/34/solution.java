import java.util.Arrays;

class Solver {
    private static final int[] FACTORIAL = {1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880};

    private static int search(String digits, int sum) {
        int total = 0;
        if (digits.length() >= 2) {
            // Every permutation gives the same sum, so only that sum can match.
            char[] candidate = Integer.toString(sum).toCharArray();
            Arrays.sort(candidate);
            if (digits.equals(new String(candidate))) {
                total = sum;
            }
        }

        // 8 * 9! < 10^7, and the smallest number grows tenfold per extra digit.
        if (digits.length() == 7) {
            return total;
        }

        char first = digits.isEmpty() ? '0' : digits.charAt(digits.length() - 1);
        for (char digit = first; digit <= '9'; digit++) {
            total += search(digits + digit, sum + FACTORIAL[digit - '0']);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(search("", 0));
    }
}
