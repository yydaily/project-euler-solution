#include <iostream>
#include <vector>
#include <iomanip>

double solve(int n, int length) {
    std::vector<double> local(n+1), race(n+1);
    local[0] = race[0] = 1;
    for (int size = 1; size <= n; ++size) {
        for (int kind = 0; kind < 2; ++kind) {
            auto& table = kind == 0 ? local : race;
            int first = kind == 0 ? 40*size : length-40*(n-size);
            double sum = 0;
            for (int i = 0; i < size; ++i) {
                double term = (first-40*i)*local[i]*table[size-1-i];
                sum += i%2 == 0 ? term : -term;
            }
            table[size] = sum/(size*(first-20*(size-1)));
        }
    }
    return (1 + race[n])/2;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve(13, 1800) << '\n';
}
