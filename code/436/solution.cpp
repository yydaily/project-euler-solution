#include <cmath>
#include <iomanip>
#include <iostream>

int main() {
    const double e = std::exp(1.0);
    // Integrating the two regions split by x = 1/2 gives this closed form.
    const double probability = (1 + e * (14 - 5 * e)) / 4;
    std::cout << std::fixed << std::setprecision(10) << probability << '\n';
}
