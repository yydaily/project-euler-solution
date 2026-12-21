class Solver {
    static long solve() {
        long a = 0, b = 3, answer = 0;
        while (b <= 1000000000000000000L) {
            answer ^= b;
            long next = a ^ (b << 1);
            a = b;
            b = next;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
