class Solver {
    private static boolean reaches89(int value) {
        while (value != 1 && value != 89) {
            int sum = 0;
            while (value > 0) {
                int digit = value % 10;
                sum += digit * digit;
                value /= 10;
            }
            value = sum;
        }
        return value == 89;
    }

    public static void main(String[] args) {
        final int digits = 7;
        // Leading zeros contribute nothing, so every start has one representation.
        int[] ways = {1};
        for (int i = 0; i < digits; i++) {
            int[] next = new int[ways.length + 81];
            for (int s = 0; s < ways.length; s++)
                for (int d = 0; d <= 9; d++)
                    next[s + d * d] += ways[s];
            ways = next;
        }

        int total = 0;
        for (int s = 1; s < ways.length; s++)
            if (reaches89(s))
                total += ways[s];
        System.out.println(total);
    }
}
