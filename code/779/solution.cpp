#include <iostream>
#include <vector>
#include <iomanip>

double solve(int limit) {
    std::vector<bool> composite(limit+1);
    for (int p = 2; p*p <= limit; ++p)
        if (!composite[p])
            for (int j = p*p; j <= limit; j += p) composite[j] = true;

    double weight = 1, total = 0, error = 0;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        double term = weight/p/(p-1)/(p-1);
        double y = term - error;
        double next = total + y;
        error = (next-total) - y;
        total = next;
        weight -= weight/p;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(12) << solve(2000000) << '\n';
}
