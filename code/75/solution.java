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
        // Every perimeter is even, so index by half the perimeter.
        final int halfLimit = 1_500_000 / 2;
        byte[] count = new byte[halfLimit + 1];
        for (int m = 2; m * (m + 1) <= halfLimit; m++) {
            // Opposite parity and coprimality generate each primitive triple once.
            for (int n = 1 + m % 2; n < m; n += 2) {
                int half = m * (m + n);
                if (half > halfLimit)
                    break;
                if (gcd(m, n) != 1)
                    continue;
                for (int h = half; h <= halfLimit; h += half)
                    if (count[h] < 2)
                        count[h]++;
            }
        }
        int answer = 0;
        for (byte c : count)
            if (c == 1)
                answer++;
        System.out.println(answer);
    }
}
