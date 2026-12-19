import java.util.Arrays;

class Solver {
    static long solve(int n) {
        boolean[] composite = new boolean[n+1];
        for (int p = 2; p*p <= n; ++p)
            if (!composite[p])
                for (int r = p*p; r <= n; r += p) composite[r] = true;

        // Local counts for a pair of angles, one angle, and two equal angles.
        int[] pairs = new int[n+1], single = new int[n+1], equal = new int[n+1];
        Arrays.fill(pairs, 1);
        Arrays.fill(single, 1);
        Arrays.fill(equal, 1);
        for (int p = 5; p <= n; p += 4) {
            if (composite[p]) continue;
            long power = p;
            for (int e = 1; power <= n; ++e, power *= p) {
                for (int r = (int) power; r <= n; r += (int) power) {
                    pairs[r] = pairs[r] / (3*e*(e-1)+1) * (3*e*(e+1)+1);
                    single[r] = single[r] / (2*e-1) * (2*e+1);
                    if (e % 2 == 0) equal[r] = equal[r] / (e-1) * (e+1);
                }
            }
        }
        long sum = 0;
        for (int r = 1; r <= n; ++r) {
            long triangles = (2*pairs[r] - 3*single[r] + 3*equal[r] - 2) / 6;
            sum += r * triangles;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
