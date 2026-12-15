class Solver {
    private static final int[] DIGITS = {1, 3, 7, 9};

    private static boolean isCircular(int n, int place) {
        int rotation = n;
        do {
            // All rotations are odd and have at least two digits.
            for (int d = 3; d * d <= rotation; d += 2) {
                if (rotation % d == 0) {
                    return false;
                }
            }
            rotation = (rotation % 10) * place + rotation / 10;
        } while (rotation != n);
        return true;
    }

    private static int countExtensions(int prefix, int place) {
        if (place == 1_000_000) {
            return 0;
        }

        int count = 0;
        // Every digit eventually becomes the units digit.
        for (int digit : DIGITS) {
            int n = prefix * 10 + digit;
            if (place > 1 && isCircular(n, place)) {
                count++;
            }
            count += countExtensions(n, place * 10);
        }
        return count;
    }

    public static void main(String[] args) {
        // Count the one-digit primes 2, 3, 5 and 7 separately.
        System.out.println(4 + countExtensions(0, 1));
    }
}
