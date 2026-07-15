import {
  useEffect,
  useState,
} from "react";

import ProfileForm from "../../components/customer/ProfileForm";

import {
  getFarmer,
  requestProfileUpdate,
} from "../../services/farmerApi";
import { useAuth } from "../../hooks/useAuth";
import { getFarmerIdFromUser } from "../../utils/tokenManager";

export default function ProfilePage() {

  const { user } = useAuth();
  const farmerId = getFarmerIdFromUser(user);

  const [farmer, setFarmer] =
    useState<any>(null);

  useEffect(() => {

    async function load() {
      try {
        const data = await getFarmer();
        setFarmer(data);
      } catch (err) {
        alert("Unable to load profile data.");
      }
    }

    load();

  }, [farmerId]);

  const handleChange = (
    e: any
  ) => {

    setFarmer({
      ...farmer,
      [e.target.name]:
        e.target.value,
    });

  };

  const handleSubmit = async () => {

    await requestProfileUpdate(farmer);

    alert(
      "Profile update request submitted"
    );

  };

  if (!farmer) {

    return <>Loading...</>;

  }

  return (

    <ProfileForm
      farmer={farmer}
      onChange={handleChange}
      onSubmit={handleSubmit}
    />

  );

}