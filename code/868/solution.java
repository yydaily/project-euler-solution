import java.util.Arrays;
class Solver {
    static long solve(String target) {
        char[] order = target.toCharArray();
        Arrays.sort(order);
        long rank = 0;
        int size = 0;
        for (char c : order) {
            int pos = 0;
            for (int j = 0; target.charAt(j) != c; ++j)
                if (target.charAt(j) < c) ++pos;
            ++size;
            rank = rank*size + (rank%2 == 1 ? pos : size-1-pos);
        }
        return rank;
    }

    public static void main(String[] args) {
        System.out.println(solve("NOWPICKBELFRYMATHS"));
    }
}
