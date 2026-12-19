#include <iostream>
#include <vector>
#include <iomanip>

double expectation() {
    // For a fixed colour, condition each draw on missing it so far.
    double absent = 1.0;
    for (int i = 0; i < 20; i++)
        absent *= (60.0-i)/(70-i);
    return 7*(1-absent);
}

int main() {
    std::cout << std::fixed << std::setprecision(9) << expectation() << '\n';
}
