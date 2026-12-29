import java.util.ArrayList;
import java.util.List;

class Solver {
    private static List<Integer> group(int value, int limit) {
        List<Integer> primes = new ArrayList<>();
        int rest = value;
        for (int p = 2; p * p <= rest; p++) {
            if (rest % p != 0)
                continue;
            rest /= p;
            if (rest % p == 0)
                return List.of();  // A radical cannot contain a squared prime.
            primes.add(p);
        }
        if (rest > 1)
            primes.add(rest);

        List<Integer> members = new ArrayList<>();
        members.add(value);
        for (int p : primes) {
            // Include entries appended during this pass to generate higher powers.
            int bound = limit / p;
            for (int i = 0; i < members.size(); i++) {
                int n = members.get(i);
                if (n <= bound)
                    members.add(n * p);
            }
        }
        return members;
    }

    public static void main(String[] args) {
        final int limit = 100_000, target = 10_000;
        int rank = target;
        for (int value = 1; value <= target; value++) {
            List<Integer> members = group(value, limit);
            if (rank <= members.size()) {
                members.sort(null);
                System.out.println(members.get(rank - 1));
                return;
            }
            rank -= members.size();
        }
    }
}
