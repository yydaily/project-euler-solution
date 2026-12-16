class Solver {
    private static int gcd(int a, int b) {
        while (b != 0) {
            int remainder = a % b;
            a = b;
            b = remainder;
        }
        return a;
    }

    public static void main(String[] args) {
        final int limit = 1_500_000;
        byte[] count = new byte[limit + 1];
        for (int m = 2; 2 * m * (m + 1) <= limit; m++) {
            // Opposite parity and coprimality generate each primitive triple once.
            for (int n = 1 + m % 2; n < m; n += 2) {
                int perimeter = 2 * m * (m + n);
                if (perimeter > limit)
                    break;
                if (gcd(m, n) != 1)
                    continue;
                for (int length = perimeter; length <= limit; length += perimeter)
                    if (count[length] < 2)
                        count[length]++;
            }
        }
        int answer = 0;
        for (byte c : count)
            if (c == 1)
                answer++;
        System.out.println(answer);
    }
}
